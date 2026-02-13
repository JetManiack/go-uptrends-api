# \MonitorResultExportSettingsAPI

All URIs are relative to *https://api.uptrends.com/v4*

Method | HTTP request | Description
------------- | ------------- | -------------
[**MonitorResultExportSettingsCreateConnectionSettings**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsCreateConnectionSettings) | **Post** /MonitorResultExportSettings/ConnectionSettings | Creates a new OpenTelemetry connection settings configuration
[**MonitorResultExportSettingsCreateRuleSet**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsCreateRuleSet) | **Post** /MonitorResultExportSettings/RuleSets | Creates a new OpenTelemetry rule set configuration
[**MonitorResultExportSettingsCreateSettings**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsCreateSettings) | **Post** /MonitorResultExportSettings | Creates a new monitor result export settings configuration
[**MonitorResultExportSettingsDeleteConnectionSettings**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsDeleteConnectionSettings) | **Delete** /MonitorResultExportSettings/ConnectionSettings/{connectionSettingsId} | Deletes an OpenTelemetry connection settings configuration
[**MonitorResultExportSettingsDeleteRuleSet**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsDeleteRuleSet) | **Delete** /MonitorResultExportSettings/RuleSets/{ruleSetId} | Deletes an OpenTelemetry rule set configuration
[**MonitorResultExportSettingsDeleteSettings**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsDeleteSettings) | **Delete** /MonitorResultExportSettings/{settingsId} | Deletes a monitor result export settings configuration
[**MonitorResultExportSettingsGetConnectionSettings**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsGetConnectionSettings) | **Get** /MonitorResultExportSettings/ConnectionSettings/{connectionSettingsId} | Returns a specific OpenTelemetry connection settings configuration
[**MonitorResultExportSettingsGetConnectionSettingsAll**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsGetConnectionSettingsAll) | **Get** /MonitorResultExportSettings/ConnectionSettings | Returns all OpenTelemetry connection settings
[**MonitorResultExportSettingsGetRuleSets**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsGetRuleSets) | **Get** /MonitorResultExportSettings/RuleSets/{ruleSetId} | Returns a specific OpenTelemetry rule set configuration
[**MonitorResultExportSettingsGetRuleSetsAll**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsGetRuleSetsAll) | **Get** /MonitorResultExportSettings/RuleSets | Returns all OpenTelemetry rule sets
[**MonitorResultExportSettingsGetSettings**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsGetSettings) | **Get** /MonitorResultExportSettings/{settingsId} | Returns a specific monitor result export settings configuration
[**MonitorResultExportSettingsGetSettingsAll**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsGetSettingsAll) | **Get** /MonitorResultExportSettings | Returns all monitor result settings for the current operator
[**MonitorResultExportSettingsUpdateConnectionSettings**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsUpdateConnectionSettings) | **Put** /MonitorResultExportSettings/ConnectionSettings/{connectionSettingsId} | Updates an existing OpenTelemetry connection settings configuration
[**MonitorResultExportSettingsUpdateRuleSet**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsUpdateRuleSet) | **Put** /MonitorResultExportSettings/RuleSets/{ruleSetId} | Updates an existing OpenTelemetry rule set configuration
[**MonitorResultExportSettingsUpdateSettings**](MonitorResultExportSettingsAPI.md#MonitorResultExportSettingsUpdateSettings) | **Put** /MonitorResultExportSettings/{settingsId} | Updates an existing monitor result export settings configuration



## MonitorResultExportSettingsCreateConnectionSettings

> OpenTelemetryConnectionSettings MonitorResultExportSettingsCreateConnectionSettings(ctx).ConnectionSettings(connectionSettings).Execute()

Creates a new OpenTelemetry connection settings configuration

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
	connectionSettings := *openapiclient.NewOpenTelemetryConnectionSettings() // OpenTelemetryConnectionSettings | The connection settings to create (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateConnectionSettings(context.Background()).ConnectionSettings(connectionSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateConnectionSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsCreateConnectionSettings`: OpenTelemetryConnectionSettings
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateConnectionSettings`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsCreateConnectionSettingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **connectionSettings** | [**OpenTelemetryConnectionSettings**](OpenTelemetryConnectionSettings.md) | The connection settings to create | 

### Return type

[**OpenTelemetryConnectionSettings**](OpenTelemetryConnectionSettings.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsCreateRuleSet

> OpenTelemetryRuleSet MonitorResultExportSettingsCreateRuleSet(ctx).RuleSet(ruleSet).Execute()

Creates a new OpenTelemetry rule set configuration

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
	ruleSet := *openapiclient.NewOpenTelemetryRuleSet() // OpenTelemetryRuleSet | The rule set to create (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateRuleSet(context.Background()).RuleSet(ruleSet).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateRuleSet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsCreateRuleSet`: OpenTelemetryRuleSet
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateRuleSet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsCreateRuleSetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ruleSet** | [**OpenTelemetryRuleSet**](OpenTelemetryRuleSet.md) | The rule set to create | 

### Return type

[**OpenTelemetryRuleSet**](OpenTelemetryRuleSet.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsCreateSettings

> MonitorResultExportSettings MonitorResultExportSettingsCreateSettings(ctx).Settings(settings).Execute()

Creates a new monitor result export settings configuration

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
	settings := *openapiclient.NewMonitorResultExportSettings("MonitorGroupId_example", openapiclient.ExportType("OpenTelemetry"), map[string]interface{}(2025-11-24T13:42:18), false, "RuleSetId_example", "ConnectionSettingsId_example") // MonitorResultExportSettings | The settings to create (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateSettings(context.Background()).Settings(settings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsCreateSettings`: MonitorResultExportSettings
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsCreateSettings`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsCreateSettingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **settings** | [**MonitorResultExportSettings**](MonitorResultExportSettings.md) | The settings to create | 

### Return type

[**MonitorResultExportSettings**](MonitorResultExportSettings.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: application/json, application/xml
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsDeleteConnectionSettings

> MonitorResultExportSettingsDeleteConnectionSettings(ctx, connectionSettingsId).Execute()

Deletes an OpenTelemetry connection settings configuration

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
	connectionSettingsId := "connectionSettingsId_example" // string | The ID of the connection settings to delete

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsDeleteConnectionSettings(context.Background(), connectionSettingsId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsDeleteConnectionSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionSettingsId** | **string** | The ID of the connection settings to delete | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsDeleteConnectionSettingsRequest struct via the builder pattern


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


## MonitorResultExportSettingsDeleteRuleSet

> MonitorResultExportSettingsDeleteRuleSet(ctx, ruleSetId).Execute()

Deletes an OpenTelemetry rule set configuration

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
	ruleSetId := "ruleSetId_example" // string | The ID of the rule set to delete

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsDeleteRuleSet(context.Background(), ruleSetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsDeleteRuleSet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleSetId** | **string** | The ID of the rule set to delete | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsDeleteRuleSetRequest struct via the builder pattern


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


## MonitorResultExportSettingsDeleteSettings

> MonitorResultExportSettingsDeleteSettings(ctx, settingsId).Execute()

Deletes a monitor result export settings configuration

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
	settingsId := "settingsId_example" // string | The ID of the settings to delete

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsDeleteSettings(context.Background(), settingsId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsDeleteSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**settingsId** | **string** | The ID of the settings to delete | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsDeleteSettingsRequest struct via the builder pattern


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


## MonitorResultExportSettingsGetConnectionSettings

> OpenTelemetryConnectionSettings MonitorResultExportSettingsGetConnectionSettings(ctx, connectionSettingsId).Execute()

Returns a specific OpenTelemetry connection settings configuration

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
	connectionSettingsId := "connectionSettingsId_example" // string | The ID of the connection settings to retrieve

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetConnectionSettings(context.Background(), connectionSettingsId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetConnectionSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsGetConnectionSettings`: OpenTelemetryConnectionSettings
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetConnectionSettings`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionSettingsId** | **string** | The ID of the connection settings to retrieve | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsGetConnectionSettingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OpenTelemetryConnectionSettings**](OpenTelemetryConnectionSettings.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsGetConnectionSettingsAll

> []OpenTelemetryConnectionSettings MonitorResultExportSettingsGetConnectionSettingsAll(ctx).Execute()

Returns all OpenTelemetry connection settings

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
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetConnectionSettingsAll(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetConnectionSettingsAll``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsGetConnectionSettingsAll`: []OpenTelemetryConnectionSettings
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetConnectionSettingsAll`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsGetConnectionSettingsAllRequest struct via the builder pattern


### Return type

[**[]OpenTelemetryConnectionSettings**](OpenTelemetryConnectionSettings.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsGetRuleSets

> OpenTelemetryRuleSet MonitorResultExportSettingsGetRuleSets(ctx, ruleSetId).Execute()

Returns a specific OpenTelemetry rule set configuration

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
	ruleSetId := "ruleSetId_example" // string | The ID of the rule set to retrieve

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetRuleSets(context.Background(), ruleSetId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetRuleSets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsGetRuleSets`: OpenTelemetryRuleSet
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetRuleSets`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleSetId** | **string** | The ID of the rule set to retrieve | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsGetRuleSetsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OpenTelemetryRuleSet**](OpenTelemetryRuleSet.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsGetRuleSetsAll

> []OpenTelemetryRuleSet MonitorResultExportSettingsGetRuleSetsAll(ctx).Execute()

Returns all OpenTelemetry rule sets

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
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetRuleSetsAll(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetRuleSetsAll``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsGetRuleSetsAll`: []OpenTelemetryRuleSet
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetRuleSetsAll`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsGetRuleSetsAllRequest struct via the builder pattern


### Return type

[**[]OpenTelemetryRuleSet**](OpenTelemetryRuleSet.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsGetSettings

> MonitorResultExportSettings MonitorResultExportSettingsGetSettings(ctx, settingsId).Execute()

Returns a specific monitor result export settings configuration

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
	settingsId := "settingsId_example" // string | The ID of the settings to retrieve

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetSettings(context.Background(), settingsId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsGetSettings`: MonitorResultExportSettings
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetSettings`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**settingsId** | **string** | The ID of the settings to retrieve | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsGetSettingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MonitorResultExportSettings**](MonitorResultExportSettings.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsGetSettingsAll

> []MonitorResultExportSettings MonitorResultExportSettingsGetSettingsAll(ctx).Execute()

Returns all monitor result settings for the current operator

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
	resp, r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetSettingsAll(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetSettingsAll``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `MonitorResultExportSettingsGetSettingsAll`: []MonitorResultExportSettings
	fmt.Fprintf(os.Stdout, "Response from `MonitorResultExportSettingsAPI.MonitorResultExportSettingsGetSettingsAll`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsGetSettingsAllRequest struct via the builder pattern


### Return type

[**[]MonitorResultExportSettings**](MonitorResultExportSettings.md)

### Authorization

[basicauth](../README.md#basicauth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/xml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## MonitorResultExportSettingsUpdateConnectionSettings

> MonitorResultExportSettingsUpdateConnectionSettings(ctx, connectionSettingsId).ConnectionSettings(connectionSettings).Execute()

Updates an existing OpenTelemetry connection settings configuration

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
	connectionSettingsId := "connectionSettingsId_example" // string | The ID of the connection settings to update
	connectionSettings := *openapiclient.NewOpenTelemetryConnectionSettings() // OpenTelemetryConnectionSettings | The connection settings to update (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsUpdateConnectionSettings(context.Background(), connectionSettingsId).ConnectionSettings(connectionSettings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsUpdateConnectionSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionSettingsId** | **string** | The ID of the connection settings to update | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsUpdateConnectionSettingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **connectionSettings** | [**OpenTelemetryConnectionSettings**](OpenTelemetryConnectionSettings.md) | The connection settings to update | 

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


## MonitorResultExportSettingsUpdateRuleSet

> MonitorResultExportSettingsUpdateRuleSet(ctx, ruleSetId).RuleSet(ruleSet).Execute()

Updates an existing OpenTelemetry rule set configuration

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
	ruleSetId := "ruleSetId_example" // string | The ID of the rule set to update
	ruleSet := *openapiclient.NewOpenTelemetryRuleSet() // OpenTelemetryRuleSet | The rule set to update (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsUpdateRuleSet(context.Background(), ruleSetId).RuleSet(ruleSet).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsUpdateRuleSet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**ruleSetId** | **string** | The ID of the rule set to update | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsUpdateRuleSetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **ruleSet** | [**OpenTelemetryRuleSet**](OpenTelemetryRuleSet.md) | The rule set to update | 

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


## MonitorResultExportSettingsUpdateSettings

> MonitorResultExportSettingsUpdateSettings(ctx, settingsId).Settings(settings).Execute()

Updates an existing monitor result export settings configuration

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
	settingsId := "settingsId_example" // string | The ID of the settings to update
	settings := *openapiclient.NewMonitorResultExportSettings("MonitorGroupId_example", openapiclient.ExportType("OpenTelemetry"), map[string]interface{}(2025-11-24T13:42:18), false, "RuleSetId_example", "ConnectionSettingsId_example") // MonitorResultExportSettings | The settings to update (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MonitorResultExportSettingsAPI.MonitorResultExportSettingsUpdateSettings(context.Background(), settingsId).Settings(settings).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorResultExportSettingsAPI.MonitorResultExportSettingsUpdateSettings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**settingsId** | **string** | The ID of the settings to update | 

### Other Parameters

Other parameters are passed through a pointer to a apiMonitorResultExportSettingsUpdateSettingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **settings** | [**MonitorResultExportSettings**](MonitorResultExportSettings.md) | The settings to update | 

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

