# \MonitorCheckAPI

All URIs are relative to *https://api.uptrends.com/v4*

Method | HTTP request | Description
------------- | ------------- | -------------
[**MonitorCheckGetAccountMonitorChecks**](MonitorCheckAPI.md#MonitorCheckGetAccountMonitorChecks) | **Get** /MonitorCheck | Returns all monitor check data.
[**MonitorCheckGetConcurrentMonitorPartialChecks**](MonitorCheckAPI.md#MonitorCheckGetConcurrentMonitorPartialChecks) | **Get** /MonitorCheck/{monitorCheckId}/Concurrent | Gets all partial checks for a concurrent monitor check
[**MonitorCheckGetConsoleLogInfo**](MonitorCheckAPI.md#MonitorCheckGetConsoleLogInfo) | **Get** /MonitorCheck/{monitorCheckId}/ConsoleLog | Returns console log information for a monitor check.
[**MonitorCheckGetFilmstrip**](MonitorCheckAPI.md#MonitorCheckGetFilmstrip) | **Get** /MonitorCheck/{monitorCheckId}/Filmstrip | Gets the filmstrip for a specified monitor check
[**MonitorCheckGetHttpDetails**](MonitorCheckAPI.md#MonitorCheckGetHttpDetails) | **Get** /MonitorCheck/{monitorCheckId}/Http | Returns HTTP details for a monitor check.
[**MonitorCheckGetMonitorCheck**](MonitorCheckAPI.md#MonitorCheckGetMonitorCheck) | **Get** /MonitorCheck/Monitor/{monitorGuid} | Returns monitor check data for a specific monitor.
[**MonitorCheckGetMonitorGroupData**](MonitorCheckAPI.md#MonitorCheckGetMonitorGroupData) | **Get** /MonitorCheck/MonitorGroup/{monitorGroupGuid} | Returns monitor check data for a specific monitor group.
[**MonitorCheckGetMultistepDetails**](MonitorCheckAPI.md#MonitorCheckGetMultistepDetails) | **Get** /MonitorCheck/{monitorCheckId}/MultiStepAPI | Returns Multi-Step API details for a monitor check.
[**MonitorCheckGetPageSourceInfo**](MonitorCheckAPI.md#MonitorCheckGetPageSourceInfo) | **Get** /MonitorCheck/{monitorCheckId}/PageSource | Returns page source information for a monitor check.
[**MonitorCheckGetPostmanDetails**](MonitorCheckAPI.md#MonitorCheckGetPostmanDetails) | **Get** /MonitorCheck/{monitorCheckId}/PostmanAPI | Returns Postman API details for a monitor check.
[**MonitorCheckGetScreenshots**](MonitorCheckAPI.md#MonitorCheckGetScreenshots) | **Get** /MonitorCheck/{monitorCheckId}/Screenshot/{screenshotId} | Gets a specific screenshot for a specified monitor check
[**MonitorCheckGetSingleMonitorCheck**](MonitorCheckAPI.md#MonitorCheckGetSingleMonitorCheck) | **Get** /MonitorCheck/{monitorCheckId} | Returns a single monitor check.
[**MonitorCheckGetTransactionDetails**](MonitorCheckAPI.md#MonitorCheckGetTransactionDetails) | **Get** /MonitorCheck/{monitorCheckId}/Transaction | Returns transaction step details for a monitor check.
[**MonitorCheckGetWaterfallInfo**](MonitorCheckAPI.md#MonitorCheckGetWaterfallInfo) | **Get** /MonitorCheck/{monitorCheckId}/Waterfall | Returns waterfall information for a monitor check.



## MonitorCheckGetAccountMonitorChecks

> MonitorCheckResponse MonitorCheckGetAccountMonitorChecks(ctx).ErrorLevel(errorLevel).ShowPartialMeasurements(showPartialMeasurements).Cursor(cursor).Sorting(sorting).Take(take).Start(start).End(end).PresetPeriod(presetPeriod).Execute()

Returns all monitor check data.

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
	errorLevel := "errorLevel_example" // string | Error level filter that should be applied. (default = NoError and above) (optional)
	showPartialMeasurements := true // bool | Show partial measurements from concurrent monitors (optional)
	cursor := "cursor_example" // string | A cursor value that should be used for traversing the dataset. (optional)
	sorting := "sorting_example" // string | Sorting direction based on timestamp. (optional) (default to "Descending")
	take := int32(56) // int32 | The number of records to return (Max value = 100) (optional) (default to 100)
	start := TODO // interface{} | The start of a custom period (can't be used together with the PresetPeriod parameter) (optional)
	end := TODO // interface{} | The end of a custom period (optional)
	presetPeriod := "presetPeriod_example" // string | The requested time period. (optional) (default to "Last24Hours")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetAccountMonitorChecks(context.Background()).ErrorLevel(errorLevel).ShowPartialMeasurements(showPartialMeasurements).Cursor(cursor).Sorting(sorting).Take(take).Start(start).End(end).PresetPeriod(presetPeriod).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetAccountMonitorChecks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetAccountMonitorChecks`: MonitorCheckResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetAccountMonitorChecks`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetAccountMonitorChecksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **errorLevel** | **string** | Error level filter that should be applied. (default &#x3D; NoError and above) | 
 **showPartialMeasurements** | **bool** | Show partial measurements from concurrent monitors | 
 **cursor** | **string** | A cursor value that should be used for traversing the dataset. | 
 **sorting** | **string** | Sorting direction based on timestamp. | [default to &quot;Descending&quot;]
 **take** | **int32** | The number of records to return (Max value &#x3D; 100) | [default to 100]
 **start** | [**interface{}**](interface{}.md) | The start of a custom period (can&#39;t be used together with the PresetPeriod parameter) | 
 **end** | [**interface{}**](interface{}.md) | The end of a custom period | 
 **presetPeriod** | **string** | The requested time period. | [default to &quot;Last24Hours&quot;]

### Return type

[**MonitorCheckResponse**](MonitorCheckResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetConcurrentMonitorPartialChecks

> MonitorCheckResponse MonitorCheckGetConcurrentMonitorPartialChecks(ctx, monitorCheckId).Execute()

Gets all partial checks for a concurrent monitor check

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the partial checks for.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetConcurrentMonitorPartialChecks(context.Background(), monitorCheckId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetConcurrentMonitorPartialChecks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetConcurrentMonitorPartialChecks`: MonitorCheckResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetConcurrentMonitorPartialChecks`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the partial checks for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetConcurrentMonitorPartialChecksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MonitorCheckResponse**](MonitorCheckResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetConsoleLogInfo

> ConsoleLogResponse MonitorCheckGetConsoleLogInfo(ctx, monitorCheckId).Step(step).Execute()

Returns console log information for a monitor check.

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the detailed data for.
	step := int32(56) // int32 | For transactions only: the transaction step to get the console log for. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetConsoleLogInfo(context.Background(), monitorCheckId).Step(step).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetConsoleLogInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetConsoleLogInfo`: ConsoleLogResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetConsoleLogInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the detailed data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetConsoleLogInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **step** | **int32** | For transactions only: the transaction step to get the console log for. | 

### Return type

[**ConsoleLogResponse**](ConsoleLogResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetFilmstrip

> FilmstripResponse MonitorCheckGetFilmstrip(ctx, monitorCheckId).Step(step).Execute()

Gets the filmstrip for a specified monitor check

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the filmstrip data for.
	step := int32(56) // int32 | For transactions only: The number of the step to get the filmstrip data for. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetFilmstrip(context.Background(), monitorCheckId).Step(step).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetFilmstrip``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetFilmstrip`: FilmstripResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetFilmstrip`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the filmstrip data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetFilmstripRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **step** | **int32** | For transactions only: The number of the step to get the filmstrip data for. | 

### Return type

[**FilmstripResponse**](FilmstripResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetHttpDetails

> HttpDetailsResponse MonitorCheckGetHttpDetails(ctx, monitorCheckId).Execute()

Returns HTTP details for a monitor check.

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the detailed data for.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetHttpDetails(context.Background(), monitorCheckId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetHttpDetails``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetHttpDetails`: HttpDetailsResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetHttpDetails`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the detailed data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetHttpDetailsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**HttpDetailsResponse**](HttpDetailsResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetMonitorCheck

> MonitorCheckResponse MonitorCheckGetMonitorCheck(ctx, monitorGuid).ErrorLevel(errorLevel).ShowPartialMeasurements(showPartialMeasurements).Cursor(cursor).Sorting(sorting).Take(take).Start(start).End(end).PresetPeriod(presetPeriod).Execute()

Returns monitor check data for a specific monitor.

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
	monitorGuid := "monitorGuid_example" // string | The Guid of the monitor to get monitor checks for.
	errorLevel := "errorLevel_example" // string | Error level filter that should be applied. (default = NoError and above) (optional)
	showPartialMeasurements := true // bool | Show partial measurements from concurrent monitors (optional)
	cursor := "cursor_example" // string | A cursor value that should be used for traversing the dataset. (optional)
	sorting := "sorting_example" // string | Sorting direction based on timestamp. (optional) (default to "Descending")
	take := int32(56) // int32 | The number of records to return (Max value = 100) (optional) (default to 100)
	start := TODO // interface{} | The start of a custom period (can't be used together with the PresetPeriod parameter) (optional)
	end := TODO // interface{} | The end of a custom period (optional)
	presetPeriod := "presetPeriod_example" // string | The requested time period. (optional) (default to "Last24Hours")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetMonitorCheck(context.Background(), monitorGuid).ErrorLevel(errorLevel).ShowPartialMeasurements(showPartialMeasurements).Cursor(cursor).Sorting(sorting).Take(take).Start(start).End(end).PresetPeriod(presetPeriod).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetMonitorCheck``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetMonitorCheck`: MonitorCheckResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetMonitorCheck`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorGuid** | **string** | The Guid of the monitor to get monitor checks for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetMonitorCheckRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **errorLevel** | **string** | Error level filter that should be applied. (default &#x3D; NoError and above) | 
 **showPartialMeasurements** | **bool** | Show partial measurements from concurrent monitors | 
 **cursor** | **string** | A cursor value that should be used for traversing the dataset. | 
 **sorting** | **string** | Sorting direction based on timestamp. | [default to &quot;Descending&quot;]
 **take** | **int32** | The number of records to return (Max value &#x3D; 100) | [default to 100]
 **start** | [**interface{}**](interface{}.md) | The start of a custom period (can&#39;t be used together with the PresetPeriod parameter) | 
 **end** | [**interface{}**](interface{}.md) | The end of a custom period | 
 **presetPeriod** | **string** | The requested time period. | [default to &quot;Last24Hours&quot;]

### Return type

[**MonitorCheckResponse**](MonitorCheckResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetMonitorGroupData

> MonitorCheckResponse MonitorCheckGetMonitorGroupData(ctx, monitorGroupGuid).ErrorLevel(errorLevel).ShowPartialMeasurements(showPartialMeasurements).Cursor(cursor).Sorting(sorting).Take(take).Start(start).End(end).PresetPeriod(presetPeriod).Execute()

Returns monitor check data for a specific monitor group.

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
	monitorGroupGuid := "monitorGroupGuid_example" // string | The Guid of the monitor group to get monitor checks for.
	errorLevel := "errorLevel_example" // string | Error level filter that should be applied. (default = NoError and above) (optional)
	showPartialMeasurements := true // bool | Show partial measurements from concurrent monitors (optional)
	cursor := "cursor_example" // string | A cursor value that should be used for traversing the dataset. (optional)
	sorting := "sorting_example" // string | Sorting direction based on timestamp. (optional) (default to "Descending")
	take := int32(56) // int32 | The number of records to return (Max value = 100) (optional) (default to 100)
	start := TODO // interface{} | The start of a custom period (can't be used together with the PresetPeriod parameter) (optional)
	end := TODO // interface{} | The end of a custom period (optional)
	presetPeriod := "presetPeriod_example" // string | The requested time period. (optional) (default to "Last24Hours")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetMonitorGroupData(context.Background(), monitorGroupGuid).ErrorLevel(errorLevel).ShowPartialMeasurements(showPartialMeasurements).Cursor(cursor).Sorting(sorting).Take(take).Start(start).End(end).PresetPeriod(presetPeriod).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetMonitorGroupData``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetMonitorGroupData`: MonitorCheckResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetMonitorGroupData`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorGroupGuid** | **string** | The Guid of the monitor group to get monitor checks for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetMonitorGroupDataRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **errorLevel** | **string** | Error level filter that should be applied. (default &#x3D; NoError and above) | 
 **showPartialMeasurements** | **bool** | Show partial measurements from concurrent monitors | 
 **cursor** | **string** | A cursor value that should be used for traversing the dataset. | 
 **sorting** | **string** | Sorting direction based on timestamp. | [default to &quot;Descending&quot;]
 **take** | **int32** | The number of records to return (Max value &#x3D; 100) | [default to 100]
 **start** | [**interface{}**](interface{}.md) | The start of a custom period (can&#39;t be used together with the PresetPeriod parameter) | 
 **end** | [**interface{}**](interface{}.md) | The end of a custom period | 
 **presetPeriod** | **string** | The requested time period. | [default to &quot;Last24Hours&quot;]

### Return type

[**MonitorCheckResponse**](MonitorCheckResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetMultistepDetails

> MsaDetailsResponse MonitorCheckGetMultistepDetails(ctx, monitorCheckId).Execute()

Returns Multi-Step API details for a monitor check.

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the detailed data for.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetMultistepDetails(context.Background(), monitorCheckId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetMultistepDetails``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetMultistepDetails`: MsaDetailsResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetMultistepDetails`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the detailed data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetMultistepDetailsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MsaDetailsResponse**](MsaDetailsResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetPageSourceInfo

> PageSourceResponse MonitorCheckGetPageSourceInfo(ctx, monitorCheckId).Step(step).Execute()

Returns page source information for a monitor check.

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the detailed data for.
	step := int32(56) // int32 | For transactions only: the transaction step to get the page source for. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetPageSourceInfo(context.Background(), monitorCheckId).Step(step).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetPageSourceInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetPageSourceInfo`: PageSourceResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetPageSourceInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the detailed data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetPageSourceInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **step** | **int32** | For transactions only: the transaction step to get the page source for. | 

### Return type

[**PageSourceResponse**](PageSourceResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetPostmanDetails

> MsaDetailsResponse MonitorCheckGetPostmanDetails(ctx, monitorCheckId).Execute()

Returns Postman API details for a monitor check.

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the detailed data for.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetPostmanDetails(context.Background(), monitorCheckId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetPostmanDetails``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetPostmanDetails`: MsaDetailsResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetPostmanDetails`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the detailed data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetPostmanDetailsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MsaDetailsResponse**](MsaDetailsResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetScreenshots

> ScreenshotResponse MonitorCheckGetScreenshots(ctx, monitorCheckId, screenshotId).Execute()

Gets a specific screenshot for a specified monitor check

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the screenshot data for.
	screenshotId := "screenshotId_example" // string | The screenshot Id of the screenshot to get.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetScreenshots(context.Background(), monitorCheckId, screenshotId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetScreenshots``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetScreenshots`: ScreenshotResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetScreenshots`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the screenshot data for. | 
**screenshotId** | **string** | The screenshot Id of the screenshot to get. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetScreenshotsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ScreenshotResponse**](ScreenshotResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetSingleMonitorCheck

> SingleMonitorCheckResponse MonitorCheckGetSingleMonitorCheck(ctx, monitorCheckId).Execute()

Returns a single monitor check.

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
	monitorCheckId := int64(789) // int64 | The Id of the monitor check to get the data for.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetSingleMonitorCheck(context.Background(), monitorCheckId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetSingleMonitorCheck``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetSingleMonitorCheck`: SingleMonitorCheckResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetSingleMonitorCheck`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The Id of the monitor check to get the data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetSingleMonitorCheckRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**SingleMonitorCheckResponse**](SingleMonitorCheckResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetTransactionDetails

> TransactionDetailsResponse MonitorCheckGetTransactionDetails(ctx, monitorCheckId).Execute()

Returns transaction step details for a monitor check.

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the detailed data for.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetTransactionDetails(context.Background(), monitorCheckId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetTransactionDetails``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetTransactionDetails`: TransactionDetailsResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetTransactionDetails`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the detailed data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetTransactionDetailsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**TransactionDetailsResponse**](TransactionDetailsResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorCheckGetWaterfallInfo

> WaterfallResponse MonitorCheckGetWaterfallInfo(ctx, monitorCheckId).Step(step).Execute()

Returns waterfall information for a monitor check.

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
	monitorCheckId := int64(789) // int64 | The monitor check Id to get the detailed data for.
	step := int32(56) // int32 | For transaction waterfalls only: the transaction step to get the waterfall for. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorCheckAPI.MonitorCheckGetWaterfallInfo(context.Background(), monitorCheckId).Step(step).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorCheckAPI.MonitorCheckGetWaterfallInfo``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorCheckGetWaterfallInfo`: WaterfallResponse
	fmt.Fprintf(os.Stdout, "Response from `MonitorCheckAPI.MonitorCheckGetWaterfallInfo`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**monitorCheckId** | **int64** | The monitor check Id to get the detailed data for. | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorCheckGetWaterfallInfoRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **step** | **int32** | For transaction waterfalls only: the transaction step to get the waterfall for. | 

### Return type

[**WaterfallResponse**](WaterfallResponse.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

