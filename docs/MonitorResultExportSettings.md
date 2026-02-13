# MonitorResultExportSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**MonitorGroupId** | **string** |  | 
**ExportType** | [**ExportType**](ExportType.md) |  | 
**LastModifiedUtc** | **map[string]interface{}** |  | 
**IsEnabled** | **bool** |  | 
**RuleSetId** | **string** |  | 
**ConnectionSettingsId** | **string** |  | 

## Methods

### NewMonitorResultExportSettings

`func NewMonitorResultExportSettings(monitorGroupId string, exportType ExportType, lastModifiedUtc map[string]interface{}, isEnabled bool, ruleSetId string, connectionSettingsId string, ) *MonitorResultExportSettings`

NewMonitorResultExportSettings instantiates a new MonitorResultExportSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorResultExportSettingsWithDefaults

`func NewMonitorResultExportSettingsWithDefaults() *MonitorResultExportSettings`

NewMonitorResultExportSettingsWithDefaults instantiates a new MonitorResultExportSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *MonitorResultExportSettings) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonitorResultExportSettings) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonitorResultExportSettings) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MonitorResultExportSettings) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMonitorGroupId

`func (o *MonitorResultExportSettings) GetMonitorGroupId() string`

GetMonitorGroupId returns the MonitorGroupId field if non-nil, zero value otherwise.

### GetMonitorGroupIdOk

`func (o *MonitorResultExportSettings) GetMonitorGroupIdOk() (*string, bool)`

GetMonitorGroupIdOk returns a tuple with the MonitorGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorGroupId

`func (o *MonitorResultExportSettings) SetMonitorGroupId(v string)`

SetMonitorGroupId sets MonitorGroupId field to given value.


### GetExportType

`func (o *MonitorResultExportSettings) GetExportType() ExportType`

GetExportType returns the ExportType field if non-nil, zero value otherwise.

### GetExportTypeOk

`func (o *MonitorResultExportSettings) GetExportTypeOk() (*ExportType, bool)`

GetExportTypeOk returns a tuple with the ExportType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportType

`func (o *MonitorResultExportSettings) SetExportType(v ExportType)`

SetExportType sets ExportType field to given value.


### GetLastModifiedUtc

`func (o *MonitorResultExportSettings) GetLastModifiedUtc() map[string]interface{}`

GetLastModifiedUtc returns the LastModifiedUtc field if non-nil, zero value otherwise.

### GetLastModifiedUtcOk

`func (o *MonitorResultExportSettings) GetLastModifiedUtcOk() (*map[string]interface{}, bool)`

GetLastModifiedUtcOk returns a tuple with the LastModifiedUtc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedUtc

`func (o *MonitorResultExportSettings) SetLastModifiedUtc(v map[string]interface{})`

SetLastModifiedUtc sets LastModifiedUtc field to given value.


### GetIsEnabled

`func (o *MonitorResultExportSettings) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *MonitorResultExportSettings) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *MonitorResultExportSettings) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.


### GetRuleSetId

`func (o *MonitorResultExportSettings) GetRuleSetId() string`

GetRuleSetId returns the RuleSetId field if non-nil, zero value otherwise.

### GetRuleSetIdOk

`func (o *MonitorResultExportSettings) GetRuleSetIdOk() (*string, bool)`

GetRuleSetIdOk returns a tuple with the RuleSetId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleSetId

`func (o *MonitorResultExportSettings) SetRuleSetId(v string)`

SetRuleSetId sets RuleSetId field to given value.


### GetConnectionSettingsId

`func (o *MonitorResultExportSettings) GetConnectionSettingsId() string`

GetConnectionSettingsId returns the ConnectionSettingsId field if non-nil, zero value otherwise.

### GetConnectionSettingsIdOk

`func (o *MonitorResultExportSettings) GetConnectionSettingsIdOk() (*string, bool)`

GetConnectionSettingsIdOk returns a tuple with the ConnectionSettingsId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionSettingsId

`func (o *MonitorResultExportSettings) SetConnectionSettingsId(v string)`

SetConnectionSettingsId sets ConnectionSettingsId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


