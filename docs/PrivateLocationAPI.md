# \PrivateLocationAPI

All URIs are relative to *https://api.uptrends.com/v4*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PrivateLocationCreateAuthorizationForPrivateLocation**](PrivateLocationAPI.md#PrivateLocationCreateAuthorizationForPrivateLocation) | **Post** /PrivateLocation/{privateLocationGuid}/Authorizations | Create private location authorizations for private location If the wanted authorizations requires other authorizations, these will be added as well
[**PrivateLocationCreatePrivateLocationCheckpoint**](PrivateLocationAPI.md#PrivateLocationCreatePrivateLocationCheckpoint) | **Post** /PrivateLocation/{privateLocationGuid}/Checkpoint | Create new checkpoint for the specified private location
[**PrivateLocationCreatePrivateLocationCheckpointForMonitorGroup**](PrivateLocationAPI.md#PrivateLocationCreatePrivateLocationCheckpointForMonitorGroup) | **Post** /PrivateLocation/{privateLocationGuid}/Checkpoint/MonitorGroup/{monitorGroupGuid} | Create new checkpoint for the specified private location
[**PrivateLocationDeleteAuthorizationForPrivateLocation**](PrivateLocationAPI.md#PrivateLocationDeleteAuthorizationForPrivateLocation) | **Delete** /PrivateLocation/{privateLocationGuid}/Authorizations | Delete private location authorization for private location
[**PrivateLocationDeletePrivateLocation**](PrivateLocationAPI.md#PrivateLocationDeletePrivateLocation) | **Delete** /PrivateLocation/{privateLocationGuid} | Deletes a private location
[**PrivateLocationDeletePrivateLocationCheckpoint**](PrivateLocationAPI.md#PrivateLocationDeletePrivateLocationCheckpoint) | **Delete** /PrivateLocation/{privateLocationGuid}/Checkpoint/{checkpointId} | Delete checkpoint of the specified private location
[**PrivateLocationGetAuthorizationsOfPrivateLocation**](PrivateLocationAPI.md#PrivateLocationGetAuthorizationsOfPrivateLocation) | **Get** /PrivateLocation/{privateLocationGuid}/Authorizations | Get private location authorizations of private location
[**PrivateLocationGetPrivateLocation**](PrivateLocationAPI.md#PrivateLocationGetPrivateLocation) | **Get** /PrivateLocation/{privateLocationGuid} | Returns the definition of the specified private location.
[**PrivateLocationGetPrivateLocationCheckpoint**](PrivateLocationAPI.md#PrivateLocationGetPrivateLocationCheckpoint) | **Get** /PrivateLocation/{privateLocationGuid}/Checkpoint/{checkpointId} | Gets a list of all checkpoint of the specified private location
[**PrivateLocationGetPrivateLocationCheckpoints**](PrivateLocationAPI.md#PrivateLocationGetPrivateLocationCheckpoints) | **Get** /PrivateLocation/{privateLocationGuid}/Checkpoint | Gets a list of all checkpoint of the specified private location
[**PrivateLocationGetPrivateLocationHealth**](PrivateLocationAPI.md#PrivateLocationGetPrivateLocationHealth) | **Get** /PrivateLocation/{privateLocationGuid}/Health | Returns the health info of the specified private location.
[**PrivateLocationGetPrivateLocations**](PrivateLocationAPI.md#PrivateLocationGetPrivateLocations) | **Get** /PrivateLocation | Returns the definition of all private locations in the account.
[**PrivateLocationGetSpecifiedPrivateCheckpointHealth**](PrivateLocationAPI.md#PrivateLocationGetSpecifiedPrivateCheckpointHealth) | **Get** /PrivateCheckpointHealth | Returns the status of the specified private checkpoints.
[**PrivateLocationPatchPrivateLocation**](PrivateLocationAPI.md#PrivateLocationPatchPrivateLocation) | **Patch** /PrivateLocation/{privateLocationGuid} | Partially updates existing private location
[**PrivateLocationPatchPrivateLocationCheckpoint**](PrivateLocationAPI.md#PrivateLocationPatchPrivateLocationCheckpoint) | **Patch** /PrivateLocation/{privateLocationGuid}/Checkpoint/{checkpointId} | Partially updates existing private location checkpoint
[**PrivateLocationPostPrivateLocation**](PrivateLocationAPI.md#PrivateLocationPostPrivateLocation) | **Post** /PrivateLocation | Creates a new private location
[**PrivateLocationPostPrivateLocationWithMonitorGroup**](PrivateLocationAPI.md#PrivateLocationPostPrivateLocationWithMonitorGroup) | **Post** /PrivateLocation/MonitorGroup/{monitorGroupGuid} | Creates a new private location for the specified monitor group
[**PrivateLocationPrivateLocationHealth**](PrivateLocationAPI.md#PrivateLocationPrivateLocationHealth) | **Get** /PrivateLocationHealth | Returns the status of the private checkpoints in the given location.
[**PrivateLocationPutPrivateLocation**](PrivateLocationAPI.md#PrivateLocationPutPrivateLocation) | **Put** /PrivateLocation/{privateLocationGuid} | Updates existing private location
[**PrivateLocationPutPrivateLocationCheckpoint**](PrivateLocationAPI.md#PrivateLocationPutPrivateLocationCheckpoint) | **Put** /PrivateLocation/{privateLocationGuid}/Checkpoint/{checkpointId} | Updates existing private location checkpoint



## PrivateLocationCreateAuthorizationForPrivateLocation

> []PrivateLocationAuthorization PrivateLocationCreateAuthorizationForPrivateLocation(ctx, privateLocationGuid).PrivateLocationAuthorization(privateLocationAuthorization).Execute()

Create private location authorizations for private location If the wanted authorizations requires other authorizations, these will be added as well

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
	privateLocationGuid := "privateLocationGuid_example" // string | The private location GUID
	privateLocationAuthorization := *openapiclient.NewPrivateLocationAuthorization(openapiclient.PrivateLocationAuthorizationType("UsePrivateLocations")) // PrivateLocationAuthorization | Authorization to add (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationCreateAuthorizationForPrivateLocation(context.Background(), privateLocationGuid).PrivateLocationAuthorization(privateLocationAuthorization).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationCreateAuthorizationForPrivateLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationCreateAuthorizationForPrivateLocation`: []PrivateLocationAuthorization
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationCreateAuthorizationForPrivateLocation`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The private location GUID | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationCreateAuthorizationForPrivateLocationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **privateLocationAuthorization** | [**PrivateLocationAuthorization**](PrivateLocationAuthorization.md) | Authorization to add | 

### Return type

[**[]PrivateLocationAuthorization**](PrivateLocationAuthorization.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationCreatePrivateLocationCheckpoint

> PrivateLocationCheckpoint PrivateLocationCreatePrivateLocationCheckpoint(ctx, privateLocationGuid).PrivateLocationCheckpoint(privateLocationCheckpoint).Execute()

Create new checkpoint for the specified private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the private location to create a checkpoint for
	privateLocationCheckpoint := *openapiclient.NewPrivateLocationCheckpoint() // PrivateLocationCheckpoint | The complete definition of the private location checkpoint that should be created. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationCreatePrivateLocationCheckpoint(context.Background(), privateLocationGuid).PrivateLocationCheckpoint(privateLocationCheckpoint).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationCreatePrivateLocationCheckpoint``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationCreatePrivateLocationCheckpoint`: PrivateLocationCheckpoint
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationCreatePrivateLocationCheckpoint`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the private location to create a checkpoint for | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationCreatePrivateLocationCheckpointRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **privateLocationCheckpoint** | [**PrivateLocationCheckpoint**](PrivateLocationCheckpoint.md) | The complete definition of the private location checkpoint that should be created. | 

### Return type

[**PrivateLocationCheckpoint**](PrivateLocationCheckpoint.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationCreatePrivateLocationCheckpointForMonitorGroup

> PrivateLocationCheckpoint PrivateLocationCreatePrivateLocationCheckpointForMonitorGroup(ctx, privateLocationGuid, monitorGroupGuid).PrivateLocationCheckpoint(privateLocationCheckpoint).Execute()

Create new checkpoint for the specified private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the private location to create a checkpoint for
	monitorGroupGuid := "monitorGroupGuid_example" // string | The Guid of the monitor group to add the checkpoint for.
	privateLocationCheckpoint := *openapiclient.NewPrivateLocationCheckpoint() // PrivateLocationCheckpoint | The complete definition of the private location checkpoint that should be created. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationCreatePrivateLocationCheckpointForMonitorGroup(context.Background(), privateLocationGuid, monitorGroupGuid).PrivateLocationCheckpoint(privateLocationCheckpoint).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationCreatePrivateLocationCheckpointForMonitorGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationCreatePrivateLocationCheckpointForMonitorGroup`: PrivateLocationCheckpoint
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationCreatePrivateLocationCheckpointForMonitorGroup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the private location to create a checkpoint for | 
**monitorGroupGuid** | **string** | The Guid of the monitor group to add the checkpoint for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationCreatePrivateLocationCheckpointForMonitorGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **privateLocationCheckpoint** | [**PrivateLocationCheckpoint**](PrivateLocationCheckpoint.md) | The complete definition of the private location checkpoint that should be created. | 

### Return type

[**PrivateLocationCheckpoint**](PrivateLocationCheckpoint.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationDeleteAuthorizationForPrivateLocation

> PrivateLocationDeleteAuthorizationForPrivateLocation(ctx, privateLocationGuid).AuthorizationGuid(authorizationGuid).Execute()

Delete private location authorization for private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | The private location GUID
	authorizationGuid := "authorizationGuid_example" // string | The authorization GUID that needs to be deleted

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PrivateLocationAPI.PrivateLocationDeleteAuthorizationForPrivateLocation(context.Background(), privateLocationGuid).AuthorizationGuid(authorizationGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationDeleteAuthorizationForPrivateLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The private location GUID | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationDeleteAuthorizationForPrivateLocationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **authorizationGuid** | **string** | The authorization GUID that needs to be deleted | 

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


## PrivateLocationDeletePrivateLocation

> PrivateLocationDeletePrivateLocation(ctx, privateLocationGuid).Execute()

Deletes a private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | Guid of the private location that needs to be deleted.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PrivateLocationAPI.PrivateLocationDeletePrivateLocation(context.Background(), privateLocationGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationDeletePrivateLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | Guid of the private location that needs to be deleted. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationDeletePrivateLocationRequest struct via the builder pattern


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


## PrivateLocationDeletePrivateLocationCheckpoint

> PrivateLocationDeletePrivateLocationCheckpoint(ctx, privateLocationGuid, checkpointId).Execute()

Delete checkpoint of the specified private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the private location to delete the specified checkpoint for
	checkpointId := int32(56) // int32 | The checkpoint id of the checkpoint to delete

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PrivateLocationAPI.PrivateLocationDeletePrivateLocationCheckpoint(context.Background(), privateLocationGuid, checkpointId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationDeletePrivateLocationCheckpoint``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the private location to delete the specified checkpoint for | 
**checkpointId** | **int32** | The checkpoint id of the checkpoint to delete | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationDeletePrivateLocationCheckpointRequest struct via the builder pattern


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


## PrivateLocationGetAuthorizationsOfPrivateLocation

> []PrivateLocationAuthorization PrivateLocationGetAuthorizationsOfPrivateLocation(ctx, privateLocationGuid).Execute()

Get private location authorizations of private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | The private location GUID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationGetAuthorizationsOfPrivateLocation(context.Background(), privateLocationGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationGetAuthorizationsOfPrivateLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationGetAuthorizationsOfPrivateLocation`: []PrivateLocationAuthorization
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationGetAuthorizationsOfPrivateLocation`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The private location GUID | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationGetAuthorizationsOfPrivateLocationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**[]PrivateLocationAuthorization**](PrivateLocationAuthorization.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationGetPrivateLocation

> PrivateLocation PrivateLocationGetPrivateLocation(ctx, privateLocationGuid).Execute()

Returns the definition of the specified private location.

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the requested private location.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationGetPrivateLocation(context.Background(), privateLocationGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationGetPrivateLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationGetPrivateLocation`: PrivateLocation
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationGetPrivateLocation`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the requested private location. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationGetPrivateLocationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**PrivateLocation**](PrivateLocation.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationGetPrivateLocationCheckpoint

> PrivateLocationCheckpoint PrivateLocationGetPrivateLocationCheckpoint(ctx, privateLocationGuid, checkpointId).Execute()

Gets a list of all checkpoint of the specified private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the private location to retrieve the specified checkpoint for
	checkpointId := int32(56) // int32 | The checkpoint id of the checkpoint to retrieve

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationGetPrivateLocationCheckpoint(context.Background(), privateLocationGuid, checkpointId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationGetPrivateLocationCheckpoint``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationGetPrivateLocationCheckpoint`: PrivateLocationCheckpoint
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationGetPrivateLocationCheckpoint`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the private location to retrieve the specified checkpoint for | 
**checkpointId** | **int32** | The checkpoint id of the checkpoint to retrieve | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationGetPrivateLocationCheckpointRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**PrivateLocationCheckpoint**](PrivateLocationCheckpoint.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationGetPrivateLocationCheckpoints

> []PrivateLocationCheckpoint PrivateLocationGetPrivateLocationCheckpoints(ctx, privateLocationGuid).Execute()

Gets a list of all checkpoint of the specified private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the private location to retrieve the checkpoints for

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationGetPrivateLocationCheckpoints(context.Background(), privateLocationGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationGetPrivateLocationCheckpoints``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationGetPrivateLocationCheckpoints`: []PrivateLocationCheckpoint
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationGetPrivateLocationCheckpoints`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the private location to retrieve the checkpoints for | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationGetPrivateLocationCheckpointsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**[]PrivateLocationCheckpoint**](PrivateLocationCheckpoint.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationGetPrivateLocationHealth

> PrivateLocationHealth PrivateLocationGetPrivateLocationHealth(ctx, privateLocationGuid).Execute()

Returns the health info of the specified private location.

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the private location to retrieve the health info from.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationGetPrivateLocationHealth(context.Background(), privateLocationGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationGetPrivateLocationHealth``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationGetPrivateLocationHealth`: PrivateLocationHealth
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationGetPrivateLocationHealth`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the private location to retrieve the health info from. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationGetPrivateLocationHealthRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**PrivateLocationHealth**](PrivateLocationHealth.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationGetPrivateLocations

> []PrivateLocation PrivateLocationGetPrivateLocations(ctx).Execute()

Returns the definition of all private locations in the account.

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
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationGetPrivateLocations(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationGetPrivateLocations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationGetPrivateLocations`: []PrivateLocation
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationGetPrivateLocations`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationGetPrivateLocationsRequest struct via the builder pattern


### Return type

[**[]PrivateLocation**](PrivateLocation.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationGetSpecifiedPrivateCheckpointHealth

> CheckpointsHealth PrivateLocationGetSpecifiedPrivateCheckpointHealth(ctx).Filter(filter).Execute()

Returns the status of the specified private checkpoints.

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
	filter := "filter_example" // string | The name/filter for the specified private checkpoints. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationGetSpecifiedPrivateCheckpointHealth(context.Background()).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationGetSpecifiedPrivateCheckpointHealth``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationGetSpecifiedPrivateCheckpointHealth`: CheckpointsHealth
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationGetSpecifiedPrivateCheckpointHealth`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationGetSpecifiedPrivateCheckpointHealthRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filter** | **string** | The name/filter for the specified private checkpoints. | 

### Return type

[**CheckpointsHealth**](CheckpointsHealth.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationPatchPrivateLocation

> PrivateLocationPatchPrivateLocation(ctx, privateLocationGuid).PrivateLocation(privateLocation).Execute()

Partially updates existing private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | Guid of the private location that should be updated.
	privateLocation := *openapiclient.NewPrivateLocation() // PrivateLocation | The partial definition of the private location that should be updated. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PrivateLocationAPI.PrivateLocationPatchPrivateLocation(context.Background(), privateLocationGuid).PrivateLocation(privateLocation).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationPatchPrivateLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | Guid of the private location that should be updated. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationPatchPrivateLocationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **privateLocation** | [**PrivateLocation**](PrivateLocation.md) | The partial definition of the private location that should be updated. | 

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


## PrivateLocationPatchPrivateLocationCheckpoint

> PrivateLocationPatchPrivateLocationCheckpoint(ctx, privateLocationGuid, checkpointId).PrivateLocationCheckpoint(privateLocationCheckpoint).Execute()

Partially updates existing private location checkpoint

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the private location to that belongs to the specified checkpoint
	checkpointId := int32(56) // int32 | The checkpoint id of the checkpoint to change
	privateLocationCheckpoint := *openapiclient.NewPrivateLocationCheckpoint() // PrivateLocationCheckpoint | The definition of the private location checkpoint that should be updated. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PrivateLocationAPI.PrivateLocationPatchPrivateLocationCheckpoint(context.Background(), privateLocationGuid, checkpointId).PrivateLocationCheckpoint(privateLocationCheckpoint).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationPatchPrivateLocationCheckpoint``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the private location to that belongs to the specified checkpoint | 
**checkpointId** | **int32** | The checkpoint id of the checkpoint to change | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationPatchPrivateLocationCheckpointRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **privateLocationCheckpoint** | [**PrivateLocationCheckpoint**](PrivateLocationCheckpoint.md) | The definition of the private location checkpoint that should be updated. | 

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


## PrivateLocationPostPrivateLocation

> PrivateLocation PrivateLocationPostPrivateLocation(ctx).PrivateLocation(privateLocation).Execute()

Creates a new private location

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
	privateLocation := *openapiclient.NewPrivateLocation() // PrivateLocation | The complete definition of the private location that should be created. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationPostPrivateLocation(context.Background()).PrivateLocation(privateLocation).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationPostPrivateLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationPostPrivateLocation`: PrivateLocation
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationPostPrivateLocation`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationPostPrivateLocationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **privateLocation** | [**PrivateLocation**](PrivateLocation.md) | The complete definition of the private location that should be created. | 

### Return type

[**PrivateLocation**](PrivateLocation.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationPostPrivateLocationWithMonitorGroup

> PrivateLocation PrivateLocationPostPrivateLocationWithMonitorGroup(ctx, monitorGroupGuid).PrivateLocation(privateLocation).Execute()

Creates a new private location for the specified monitor group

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
	monitorGroupGuid := "monitorGroupGuid_example" // string | The Guid of the monitor group to add the checkpoints of the private location for.
	privateLocation := *openapiclient.NewPrivateLocation() // PrivateLocation | The complete definition of the private location that should be created. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationPostPrivateLocationWithMonitorGroup(context.Background(), monitorGroupGuid).PrivateLocation(privateLocation).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationPostPrivateLocationWithMonitorGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationPostPrivateLocationWithMonitorGroup`: PrivateLocation
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationPostPrivateLocationWithMonitorGroup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorGroupGuid** | **string** | The Guid of the monitor group to add the checkpoints of the private location for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationPostPrivateLocationWithMonitorGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **privateLocation** | [**PrivateLocation**](PrivateLocation.md) | The complete definition of the private location that should be created. | 

### Return type

[**PrivateLocation**](PrivateLocation.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationPrivateLocationHealth

> CheckpointsHealth PrivateLocationPrivateLocationHealth(ctx).RegionId(regionId).Execute()

Returns the status of the private checkpoints in the given location.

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
	regionId := int32(56) // int32 | The id of the region.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PrivateLocationAPI.PrivateLocationPrivateLocationHealth(context.Background()).RegionId(regionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationPrivateLocationHealth``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PrivateLocationPrivateLocationHealth`: CheckpointsHealth
	fmt.Fprintf(os.Stdout, "Response from `PrivateLocationAPI.PrivateLocationPrivateLocationHealth`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationPrivateLocationHealthRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **regionId** | **int32** | The id of the region. | 

### Return type

[**CheckpointsHealth**](CheckpointsHealth.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PrivateLocationPutPrivateLocation

> PrivateLocationPutPrivateLocation(ctx, privateLocationGuid).PrivateLocation(privateLocation).Execute()

Updates existing private location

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
	privateLocationGuid := "privateLocationGuid_example" // string | Guid of the private location that should be updated.
	privateLocation := *openapiclient.NewPrivateLocation() // PrivateLocation | The complete definition of the private location that should be updated. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PrivateLocationAPI.PrivateLocationPutPrivateLocation(context.Background(), privateLocationGuid).PrivateLocation(privateLocation).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationPutPrivateLocation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | Guid of the private location that should be updated. | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationPutPrivateLocationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **privateLocation** | [**PrivateLocation**](PrivateLocation.md) | The complete definition of the private location that should be updated. | 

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


## PrivateLocationPutPrivateLocationCheckpoint

> PrivateLocationPutPrivateLocationCheckpoint(ctx, privateLocationGuid, checkpointId).PrivateLocationCheckpoint(privateLocationCheckpoint).Execute()

Updates existing private location checkpoint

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
	privateLocationGuid := "privateLocationGuid_example" // string | The Guid of the private location to that belongs to the specified checkpoint
	checkpointId := int32(56) // int32 | The checkpoint id of the checkpoint to change
	privateLocationCheckpoint := *openapiclient.NewPrivateLocationCheckpoint() // PrivateLocationCheckpoint | The complete definition of the private location checkpoint that should be updated. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.PrivateLocationAPI.PrivateLocationPutPrivateLocationCheckpoint(context.Background(), privateLocationGuid, checkpointId).PrivateLocationCheckpoint(privateLocationCheckpoint).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PrivateLocationAPI.PrivateLocationPutPrivateLocationCheckpoint``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**privateLocationGuid** | **string** | The Guid of the private location to that belongs to the specified checkpoint | 
**checkpointId** | **int32** | The checkpoint id of the checkpoint to change | 

### Other Parameters

Other parameters are passed through a pointer to a apiPrivateLocationPutPrivateLocationCheckpointRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **privateLocationCheckpoint** | [**PrivateLocationCheckpoint**](PrivateLocationCheckpoint.md) | The complete definition of the private location checkpoint that should be updated. | 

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

