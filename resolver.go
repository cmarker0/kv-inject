package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azsecrets"
)

type KeyVaultResolver struct {
	credential  *azidentity.DefaultAzureCredential
	clients     map[string]*azsecrets.Client
	clientMutex sync.RWMutex
}

type ResolveResult struct {
	Reference *KVReference
	Value     string
	Error     error
}

func NewKeyVaultResolver(ctx context.Context) (*KeyVaultResolver, error) {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create Azure credential: %w", err)
	}

	return &KeyVaultResolver{
		credential: cred,
		clients:    make(map[string]*azsecrets.Client),
	}, nil
}

func (r *KeyVaultResolver) getClient(keyVaultName string) (*azsecrets.Client, error) {
	// Check if client already exists (read lock)
	r.clientMutex.RLock()
	client, exists := r.clients[keyVaultName]
	r.clientMutex.RUnlock()

	if exists {
		return client, nil
	}

	// Create new client (write lock)
	r.clientMutex.Lock()
	defer r.clientMutex.Unlock()

	// Double-check in case another goroutine created it
	if client, exists := r.clients[keyVaultName]; exists {
		return client, nil
	}

	vaultURL := fmt.Sprintf("https://%s.vault.azure.net/", keyVaultName)
	client, err := azsecrets.NewClient(vaultURL, r.credential, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create client for %s: %w", keyVaultName, err)
	}

	r.clients[keyVaultName] = client
	return client, nil
}

func (r *KeyVaultResolver) ResolveSecrets(ctx context.Context, references []*KVReference, maxConcurrency int) ([]*ResolveResult, error) {
	// Group references by Key Vault
	vaultGroups := make(map[string][]*KVReference)
	for _, ref := range references {
		vaultGroups[ref.KeyVaultName] = append(vaultGroups[ref.KeyVaultName], ref)
	}

	// Process each vault's secrets
	results := make([]*ResolveResult, 0, len(references))
	var resultsMutex sync.Mutex

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, maxConcurrency)

	for vaultName, refs := range vaultGroups {
		// Process in batches of 20
		for i := 0; i < len(refs); i += 20 {
			end := i + 20
			if end > len(refs) {
				end = len(refs)
			}
			batch := refs[i:end]

			wg.Add(1)
			go func(vault string, batchRefs []*KVReference) {
				defer wg.Done()

				semaphore <- struct{}{}        // Acquire
				defer func() { <-semaphore }() // Release

				batchResults := r.resolveBatch(ctx, vault, batchRefs)

				resultsMutex.Lock()
				results = append(results, batchResults...)
				resultsMutex.Unlock()
			}(vaultName, batch)
		}
	}

	wg.Wait()
	return results, nil
}

func (r *KeyVaultResolver) resolveBatch(ctx context.Context, vaultName string, references []*KVReference) []*ResolveResult {
	client, err := r.getClient(vaultName)
	if err != nil {
		// If we can't get the client, all references fail
		results := make([]*ResolveResult, len(references))
		for i, ref := range references {
			results[i] = &ResolveResult{
				Reference: ref,
				Error:     err,
			}
		}
		return results
	}

	// Resolve secrets concurrently within the batch
	results := make([]*ResolveResult, len(references))
	var wg sync.WaitGroup

	for i, ref := range references {
		wg.Add(1)
		go func(idx int, reference *KVReference) {
			defer wg.Done()
			results[idx] = r.resolveSecret(ctx, client, reference)
		}(i, ref)
	}

	wg.Wait()
	return results
}

func (r *KeyVaultResolver) resolveSecret(ctx context.Context, client *azsecrets.Client, ref *KVReference) *ResolveResult {
	result := &ResolveResult{
		Reference: ref,
	}

	resp, err := client.GetSecret(ctx, ref.SecretName, ref.VersionID, nil)
	if err != nil {
		// Try to extract the error message from Azure Key Vault response
		errorMsg := extractAzureErrorMessage(err)
		result.Error = fmt.Errorf("%s", errorMsg)
		return result
	}

	if resp.Value == nil {
		result.Error = fmt.Errorf("secret value is nil")
		return result
	}

	result.Value = *resp.Value
	return result
}

// extractAzureErrorMessage attempts to extract the error.message field from Azure Key Vault errors
func extractAzureErrorMessage(err error) string {
	// Try to cast to ResponseError which contains the raw response
	var respErr *azcore.ResponseError
	if errors.As(err, &respErr) {
		// Read the response body
		if respErr.RawResponse != nil && respErr.RawResponse.Body != nil {
			bodyBytes, readErr := io.ReadAll(respErr.RawResponse.Body)
			if readErr == nil {
				// Parse the error body to extract the message
				var errorResponse struct {
					Error struct {
						Code    string `json:"code"`
						Message string `json:"message"`
					} `json:"error"`
				}

				if jsonErr := json.Unmarshal(bodyBytes, &errorResponse); jsonErr == nil {
					if errorResponse.Error.Message != "" {
						return errorResponse.Error.Message
					}
				}
			}
		}
	}

	// Fall back to the original error message
	return err.Error()
}
