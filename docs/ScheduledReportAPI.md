# \ScheduledReportAPI

All URIs are relative to *https://api.uptrends.com/v4*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ScheduledReportCreateScheduledReport**](ScheduledReportAPI.md#ScheduledReportCreateScheduledReport) | **Post** /ScheduledReport | Creates a new scheduled report.
[**ScheduledReportDeleteSpecifiedScheduledReport**](ScheduledReportAPI.md#ScheduledReportDeleteSpecifiedScheduledReport) | **Delete** /ScheduledReport/{scheduledReportGuid} | Delete the specified scheduled report.
[**ScheduledReportGetAllScheduledReports**](ScheduledReportAPI.md#ScheduledReportGetAllScheduledReports) | **Get** /ScheduledReport | Returns data for all scheduled reports.
[**ScheduledReportGetSpecifiedScheduledReport**](ScheduledReportAPI.md#ScheduledReportGetSpecifiedScheduledReport) | **Get** /ScheduledReport/{scheduledReportGuid} | Returns data for the specified scheduled report.
[**ScheduledReportPartiallyUpdateScheduledReport**](ScheduledReportAPI.md#ScheduledReportPartiallyUpdateScheduledReport) | **Patch** /ScheduledReport/{scheduledReportGuid} | Partially update the specified scheduled report.
[**ScheduledReportUpdateScheduledReport**](ScheduledReportAPI.md#ScheduledReportUpdateScheduledReport) | **Put** /ScheduledReport/{scheduledReportGuid} | Update the specified scheduled report.



## ScheduledReportCreateScheduledReport

> ScheduledReport ScheduledReportCreateScheduledReport(ctx).ScheduledReport(scheduledReport).Execute()

Creates a new scheduled report.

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
	scheduledReport := *openapiclient.NewScheduledReport() // ScheduledReport | The details for the scheduled report. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduledReportAPI.ScheduledReportCreateScheduledReport(context.Background()).ScheduledReport(scheduledReport).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduledReportAPI.ScheduledReportCreateScheduledReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScheduledReportCreateScheduledReport`: ScheduledReport
	fmt.Fprintf(os.Stdout, "Response from `ScheduledReportAPI.ScheduledReportCreateScheduledReport`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiScheduledReportCreateScheduledReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scheduledReport** | [**ScheduledReport**](ScheduledReport.md) | The details for the scheduled report. | 

### Return type

[**ScheduledReport**](ScheduledReport.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ScheduledReportDeleteSpecifiedScheduledReport

> ScheduledReportDeleteSpecifiedScheduledReport(ctx, scheduledReportGuid).Execute()

Delete the specified scheduled report.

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
	scheduledReportGuid := "scheduledReportGuid_example" // string | The guid of the specified scheduled report.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ScheduledReportAPI.ScheduledReportDeleteSpecifiedScheduledReport(context.Background(), scheduledReportGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduledReportAPI.ScheduledReportDeleteSpecifiedScheduledReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduledReportGuid** | **string** | The guid of the specified scheduled report. | 

### Other Parameters

Other parameters are passed through a pointer to a apiScheduledReportDeleteSpecifiedScheduledReportRequest struct via the builder pattern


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


## ScheduledReportGetAllScheduledReports

> []ScheduledReport ScheduledReportGetAllScheduledReports(ctx).Execute()

Returns data for all scheduled reports.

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
	resp, r, err := apiClient.ScheduledReportAPI.ScheduledReportGetAllScheduledReports(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduledReportAPI.ScheduledReportGetAllScheduledReports``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScheduledReportGetAllScheduledReports`: []ScheduledReport
	fmt.Fprintf(os.Stdout, "Response from `ScheduledReportAPI.ScheduledReportGetAllScheduledReports`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiScheduledReportGetAllScheduledReportsRequest struct via the builder pattern


### Return type

[**[]ScheduledReport**](ScheduledReport.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ScheduledReportGetSpecifiedScheduledReport

> ScheduledReport ScheduledReportGetSpecifiedScheduledReport(ctx, scheduledReportGuid).Execute()

Returns data for the specified scheduled report.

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
	scheduledReportGuid := "scheduledReportGuid_example" // string | The guid of the specified scheduled report.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduledReportAPI.ScheduledReportGetSpecifiedScheduledReport(context.Background(), scheduledReportGuid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduledReportAPI.ScheduledReportGetSpecifiedScheduledReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScheduledReportGetSpecifiedScheduledReport`: ScheduledReport
	fmt.Fprintf(os.Stdout, "Response from `ScheduledReportAPI.ScheduledReportGetSpecifiedScheduledReport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduledReportGuid** | **string** | The guid of the specified scheduled report. | 

### Other Parameters

Other parameters are passed through a pointer to a apiScheduledReportGetSpecifiedScheduledReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ScheduledReport**](ScheduledReport.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ScheduledReportPartiallyUpdateScheduledReport

> ScheduledReport ScheduledReportPartiallyUpdateScheduledReport(ctx, scheduledReportGuid).ScheduledReport(scheduledReport).Execute()

Partially update the specified scheduled report.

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
	scheduledReportGuid := "scheduledReportGuid_example" // string | The guid of the specified scheduled report.
	scheduledReport := *openapiclient.NewScheduledReport() // ScheduledReport | The details for the scheduled report. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduledReportAPI.ScheduledReportPartiallyUpdateScheduledReport(context.Background(), scheduledReportGuid).ScheduledReport(scheduledReport).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduledReportAPI.ScheduledReportPartiallyUpdateScheduledReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScheduledReportPartiallyUpdateScheduledReport`: ScheduledReport
	fmt.Fprintf(os.Stdout, "Response from `ScheduledReportAPI.ScheduledReportPartiallyUpdateScheduledReport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduledReportGuid** | **string** | The guid of the specified scheduled report. | 

### Other Parameters

Other parameters are passed through a pointer to a apiScheduledReportPartiallyUpdateScheduledReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **scheduledReport** | [**ScheduledReport**](ScheduledReport.md) | The details for the scheduled report. | 

### Return type

[**ScheduledReport**](ScheduledReport.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ScheduledReportUpdateScheduledReport

> ScheduledReport ScheduledReportUpdateScheduledReport(ctx, scheduledReportGuid).ScheduledReport(scheduledReport).Execute()

Update the specified scheduled report.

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
	scheduledReportGuid := "scheduledReportGuid_example" // string | The guid of the specified scheduled report.
	scheduledReport := *openapiclient.NewScheduledReport() // ScheduledReport | The details for the scheduled report. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScheduledReportAPI.ScheduledReportUpdateScheduledReport(context.Background(), scheduledReportGuid).ScheduledReport(scheduledReport).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScheduledReportAPI.ScheduledReportUpdateScheduledReport``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ScheduledReportUpdateScheduledReport`: ScheduledReport
	fmt.Fprintf(os.Stdout, "Response from `ScheduledReportAPI.ScheduledReportUpdateScheduledReport`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**scheduledReportGuid** | **string** | The guid of the specified scheduled report. | 

### Other Parameters

Other parameters are passed through a pointer to a apiScheduledReportUpdateScheduledReportRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **scheduledReport** | [**ScheduledReport**](ScheduledReport.md) | The details for the scheduled report. | 

### Return type

[**ScheduledReport**](ScheduledReport.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

