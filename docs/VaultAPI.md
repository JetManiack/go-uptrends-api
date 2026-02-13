# \VaultAPI

All URIs are relative to *https://api.uptrends.com/v4*

Method | HTTP request | Description
------------- | ------------- | -------------
[**VaultCreateAuthorizationForVaultSection**](VaultAPI.md#VaultCreateAuthorizationForVaultSection) | **Post** /VaultSection/{vaultSectionGuid}/Authorization | Creates a new authorization for the specified vault section.
[**VaultCreateNewVaultItem**](VaultAPI.md#VaultCreateNewVaultItem) | **Post** /VaultItem | Creates a new vault item.
[**VaultCreateNewVaultSection**](VaultAPI.md#VaultCreateNewVaultSection) | **Post** /VaultSection | Creates a new vault section.
[**VaultDeleteAuthorizationForVaultSection**](VaultAPI.md#VaultDeleteAuthorizationForVaultSection) | **Delete** /VaultSection/{vaultSectionGuid}/Authorization/{authorizationGuid} | Deletes the specified authorization for the specified vault section.
[**VaultDeleteVaultItem**](VaultAPI.md#VaultDeleteVaultItem) | **Delete** /VaultItem/{vaultItemGuid} | Deletes the specified vault item.
[**VaultDeleteVaultSection**](VaultAPI.md#VaultDeleteVaultSection) | **Delete** /VaultSection/{vaultSectionGuid} | Deletes the specified vault section.
[**VaultGetAllVaultItems**](VaultAPI.md#VaultGetAllVaultItems) | **Get** /VaultItem | Returns all vault items.
[**VaultGetAllVaultSections**](VaultAPI.md#VaultGetAllVaultSections) | **Get** /VaultSection | Returns all vault sections.
[**VaultGetAuthorizationsForVaultSection**](VaultAPI.md#VaultGetAuthorizationsForVaultSection) | **Get** /VaultSection/{vaultSectionGuid}/Authorization | Returns all authorizations for the specified vault section.
[**VaultGetVaultItem**](VaultAPI.md#VaultGetVaultItem) | **Get** /VaultItem/{vaultItemGuid} | Returns the specified vault item.
[**VaultGetVaultSection**](VaultAPI.md#VaultGetVaultSection) | **Get** /VaultSection/{vaultSectionGuid} | Returns the specified vault section.
[**VaultPartiallyUpdateVaultItem**](VaultAPI.md#VaultPartiallyUpdateVaultItem) | **Patch** /VaultItem/{vaultItemGuid} | Partially updates the specified vault item.
[**VaultUpdateVaultItem**](VaultAPI.md#VaultUpdateVaultItem) | **Put** /VaultItem/{vaultItemGuid} | Updates the specified vault item.
[**VaultUpdateVaultSection**](VaultAPI.md#VaultUpdateVaultSection) | **Put** /VaultSection/{vaultSectionGuid} | Updates the specified vault section.



## VaultCreateAuthorizationForVaultSection

> VaultSectionAuthorization VaultCreateAuthorizationForVaultSection(ctx, vaultSectionGuid).Authorization(authorization).Execute()

Creates a new authorization for the specified vault section.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultSectionGuid := "vaultSectionGuid_example" // string | The Guid of the vault section for which to create the new authorization.
	authorization := *openapiclient.NewVaultSectionAuthorization(openapiclient.VaultSectionAuthorizationType("ViewVaultSection")) // VaultSectionAuthorization | Authorization to create. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VaultAPI.VaultCreateAuthorizationForVaultSection(context.Background(), vaultSectionGuid).Authorization(authorization).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultCreateAuthorizationForVaultSection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VaultCreateAuthorizationForVaultSection`: VaultSectionAuthorization
	fmt.Fprintf(os.Stdout, "Response from `VaultAPI.VaultCreateAuthorizationForVaultSection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultSectionGuid** | **string** | The Guid of the vault section for which to create the new authorization. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultCreateAuthorizationForVaultSectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **authorization** | [**VaultSectionAuthorization**](VaultSectionAuthorization.md) | Authorization to create. | 

### Return type

[**VaultSectionAuthorization**](VaultSectionAuthorization.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultCreateNewVaultItem

> VaultItem VaultCreateNewVaultItem(ctx).Item(item).Execute()

Creates a new vault item.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	item := *openapiclient.NewVaultItem() // VaultItem | The item to create (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VaultAPI.VaultCreateNewVaultItem(context.Background()).Item(item).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultCreateNewVaultItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VaultCreateNewVaultItem`: VaultItem
	fmt.Fprintf(os.Stdout, "Response from `VaultAPI.VaultCreateNewVaultItem`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVaultCreateNewVaultItemRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **item** | [**VaultItem**](VaultItem.md) | The item to create | 

### Return type

[**VaultItem**](VaultItem.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultCreateNewVaultSection

> VaultSection VaultCreateNewVaultSection(ctx).Section(section).Execute()

Creates a new vault section.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	section := *openapiclient.NewVaultSection("VaultSectionGuid_example") // VaultSection | The attributes of the vault section that should be created. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VaultAPI.VaultCreateNewVaultSection(context.Background()).Section(section).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultCreateNewVaultSection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VaultCreateNewVaultSection`: VaultSection
	fmt.Fprintf(os.Stdout, "Response from `VaultAPI.VaultCreateNewVaultSection`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVaultCreateNewVaultSectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **section** | [**VaultSection**](VaultSection.md) | The attributes of the vault section that should be created. | 

### Return type

[**VaultSection**](VaultSection.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultDeleteAuthorizationForVaultSection

> VaultDeleteAuthorizationForVaultSection(ctx, vaultSectionGuid, authorizationGuid).Execute()

Deletes the specified authorization for the specified vault section.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultSectionGuid := "vaultSectionGuid_example" // string | The Guid of the vault section for which the authorization should be deleted.
	authorizationGuid := "authorizationGuid_example" // string | The Guid of the authorization that should be deleted.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.VaultAPI.VaultDeleteAuthorizationForVaultSection(context.Background(), vaultSectionGuid, authorizationGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultDeleteAuthorizationForVaultSection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultSectionGuid** | **string** | The Guid of the vault section for which the authorization should be deleted. | 
**authorizationGuid** | **string** | The Guid of the authorization that should be deleted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultDeleteAuthorizationForVaultSectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

 (empty response body)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultDeleteVaultItem

> VaultDeleteVaultItem(ctx, vaultItemGuid).Execute()

Deletes the specified vault item.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultItemGuid := "vaultItemGuid_example" // string | The Guid of the vault item that should be deleted.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.VaultAPI.VaultDeleteVaultItem(context.Background(), vaultItemGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultDeleteVaultItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultItemGuid** | **string** | The Guid of the vault item that should be deleted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultDeleteVaultItemRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultDeleteVaultSection

> VaultDeleteVaultSection(ctx, vaultSectionGuid).Execute()

Deletes the specified vault section.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultSectionGuid := "vaultSectionGuid_example" // string | The Guid of the vault section that should be deleted.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.VaultAPI.VaultDeleteVaultSection(context.Background(), vaultSectionGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultDeleteVaultSection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultSectionGuid** | **string** | The Guid of the vault section that should be deleted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultDeleteVaultSectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultGetAllVaultItems

> []VaultItem VaultGetAllVaultItems(ctx).Execute()

Returns all vault items.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VaultAPI.VaultGetAllVaultItems(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultGetAllVaultItems``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VaultGetAllVaultItems`: []VaultItem
	fmt.Fprintf(os.Stdout, "Response from `VaultAPI.VaultGetAllVaultItems`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiVaultGetAllVaultItemsRequest struct via the builder pattern


### Return type

[**[]VaultItem**](VaultItem.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultGetAllVaultSections

> []VaultSection VaultGetAllVaultSections(ctx).Execute()

Returns all vault sections.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VaultAPI.VaultGetAllVaultSections(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultGetAllVaultSections``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VaultGetAllVaultSections`: []VaultSection
	fmt.Fprintf(os.Stdout, "Response from `VaultAPI.VaultGetAllVaultSections`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiVaultGetAllVaultSectionsRequest struct via the builder pattern


### Return type

[**[]VaultSection**](VaultSection.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultGetAuthorizationsForVaultSection

> VaultSectionAuthorization VaultGetAuthorizationsForVaultSection(ctx, vaultSectionGuid).Execute()

Returns all authorizations for the specified vault section.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultSectionGuid := "vaultSectionGuid_example" // string | The Guid of the vault section for which to return authorizations.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VaultAPI.VaultGetAuthorizationsForVaultSection(context.Background(), vaultSectionGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultGetAuthorizationsForVaultSection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VaultGetAuthorizationsForVaultSection`: VaultSectionAuthorization
	fmt.Fprintf(os.Stdout, "Response from `VaultAPI.VaultGetAuthorizationsForVaultSection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultSectionGuid** | **string** | The Guid of the vault section for which to return authorizations. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultGetAuthorizationsForVaultSectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**VaultSectionAuthorization**](VaultSectionAuthorization.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultGetVaultItem

> VaultItem VaultGetVaultItem(ctx, vaultItemGuid).Execute()

Returns the specified vault item.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultItemGuid := "vaultItemGuid_example" // string | The Guid of the requested vault item.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VaultAPI.VaultGetVaultItem(context.Background(), vaultItemGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultGetVaultItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VaultGetVaultItem`: VaultItem
	fmt.Fprintf(os.Stdout, "Response from `VaultAPI.VaultGetVaultItem`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultItemGuid** | **string** | The Guid of the requested vault item. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultGetVaultItemRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**VaultItem**](VaultItem.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultGetVaultSection

> VaultSection VaultGetVaultSection(ctx, vaultSectionGuid).Execute()

Returns the specified vault section.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultSectionGuid := "vaultSectionGuid_example" // string | The Guid of the requested vault section.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VaultAPI.VaultGetVaultSection(context.Background(), vaultSectionGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultGetVaultSection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VaultGetVaultSection`: VaultSection
	fmt.Fprintf(os.Stdout, "Response from `VaultAPI.VaultGetVaultSection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultSectionGuid** | **string** | The Guid of the requested vault section. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultGetVaultSectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**VaultSection**](VaultSection.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultPartiallyUpdateVaultItem

> VaultPartiallyUpdateVaultItem(ctx, vaultItemGuid).Item(item).Execute()

Partially updates the specified vault item.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultItemGuid := "vaultItemGuid_example" // string | The Guid of the vault item that should be updated.
	item := *openapiclient.NewVaultItem() // VaultItem | Part of the definition of the vault item that should be updated. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.VaultAPI.VaultPartiallyUpdateVaultItem(context.Background(), vaultItemGuid).Item(item).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultPartiallyUpdateVaultItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultItemGuid** | **string** | The Guid of the vault item that should be updated. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultPartiallyUpdateVaultItemRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **item** | [**VaultItem**](VaultItem.md) | Part of the definition of the vault item that should be updated. | 

### Return type

 (empty response body)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultUpdateVaultItem

> VaultUpdateVaultItem(ctx, vaultItemGuid).Item(item).Execute()

Updates the specified vault item.



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultItemGuid := "vaultItemGuid_example" // string | The Guid of the vault item that should be updated.
	item := *openapiclient.NewVaultItem() // VaultItem | The complete definition of the vault item that should be updated. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.VaultAPI.VaultUpdateVaultItem(context.Background(), vaultItemGuid).Item(item).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultUpdateVaultItem``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultItemGuid** | **string** | The Guid of the vault item that should be updated. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultUpdateVaultItemRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **item** | [**VaultItem**](VaultItem.md) | The complete definition of the vault item that should be updated. | 

### Return type

 (empty response body)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VaultUpdateVaultSection

> VaultUpdateVaultSection(ctx, vaultSectionGuid).Item(item).Execute()

Updates the specified vault section.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/JetManiack/go-uptrends-api"
)

func main() {
	vaultSectionGuid := "vaultSectionGuid_example" // string | The Guid of the vault section that should be updated.
	item := *openapiclient.NewVaultSection("VaultSectionGuid_example") // VaultSection |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.VaultAPI.VaultUpdateVaultSection(context.Background(), vaultSectionGuid).Item(item).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VaultAPI.VaultUpdateVaultSection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vaultSectionGuid** | **string** | The Guid of the vault section that should be updated. | 

### Other Parameters

Other parameters are passed through a pointer to a apiVaultUpdateVaultSectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **item** | [**VaultSection**](VaultSection.md) |  | 

### Return type

 (empty response body)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

