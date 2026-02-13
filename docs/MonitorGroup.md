# MonitorGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MonitorGroupGuid** | Pointer to **string** | The unique identifier of this monitor group | [optional] 
**Description** | Pointer to **string** | The descriptive name of this probe group | [optional] 
**IsAll** | **bool** | Indicates whether this is the default group for all probes | 
**IsQuotaUnlimited** | Pointer to **bool** | Indicates whether the monitor quota is unlimited Only administrators can change this | [optional] 
**BasicMonitorQuota** | Pointer to **int32** | The uptime monitor quota for the monitor group Only administrators can change this | [optional] 
**UsedBasicMonitorQuota** | Pointer to **int32** | The used uptime monitor quota for the monitor group | [optional] 
**BrowserMonitorQuota** | Pointer to **int32** | The browser monitor quota for the monitor group Only administrators can change this | [optional] 
**UsedBrowserMonitorQuota** | Pointer to **int32** | The used browser monitor quota for the monitor group | [optional] 
**TransactionMonitorQuota** | Pointer to **int32** | The transaction monitor quota for the monitor group Only administrators can change this | [optional] 
**UsedTransactionMonitorQuota** | Pointer to **int32** | The used transaction monitor quota for the monitor group | [optional] 
**ApiMonitorQuota** | Pointer to **int32** | The api monitor quota for the monitor group Only administrators can change this | [optional] 
**UsedApiMonitorQuota** | Pointer to **int32** | The used api monitor quota for the monitor group | [optional] 
**UnifiedCreditsQuota** | Pointer to **int32** | The unified credits monitor quota for the monitor group Only administrators can change this | [optional] 
**UsedUnifiedCreditsQuota** | Pointer to **int32** | The used unified credits monitor quota for the monitor group | [optional] 
**ClassicQuota** | Pointer to **int32** | The classic quota for the monitor group Only administrators can change this | [optional] 
**UsedClassicQuota** | Pointer to **int32** | The used classic quota for the monitor group | [optional] 

## Methods

### NewMonitorGroup

`func NewMonitorGroup(isAll bool, ) *MonitorGroup`

NewMonitorGroup instantiates a new MonitorGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorGroupWithDefaults

`func NewMonitorGroupWithDefaults() *MonitorGroup`

NewMonitorGroupWithDefaults instantiates a new MonitorGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonitorGroupGuid

`func (o *MonitorGroup) GetMonitorGroupGuid() string`

GetMonitorGroupGuid returns the MonitorGroupGuid field if non-nil, zero value otherwise.

### GetMonitorGroupGuidOk

`func (o *MonitorGroup) GetMonitorGroupGuidOk() (*string, bool)`

GetMonitorGroupGuidOk returns a tuple with the MonitorGroupGuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorGroupGuid

`func (o *MonitorGroup) SetMonitorGroupGuid(v string)`

SetMonitorGroupGuid sets MonitorGroupGuid field to given value.

### HasMonitorGroupGuid

`func (o *MonitorGroup) HasMonitorGroupGuid() bool`

HasMonitorGroupGuid returns a boolean if a field has been set.

### GetDescription

`func (o *MonitorGroup) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MonitorGroup) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MonitorGroup) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *MonitorGroup) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIsAll

`func (o *MonitorGroup) GetIsAll() bool`

GetIsAll returns the IsAll field if non-nil, zero value otherwise.

### GetIsAllOk

`func (o *MonitorGroup) GetIsAllOk() (*bool, bool)`

GetIsAllOk returns a tuple with the IsAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAll

`func (o *MonitorGroup) SetIsAll(v bool)`

SetIsAll sets IsAll field to given value.


### GetIsQuotaUnlimited

`func (o *MonitorGroup) GetIsQuotaUnlimited() bool`

GetIsQuotaUnlimited returns the IsQuotaUnlimited field if non-nil, zero value otherwise.

### GetIsQuotaUnlimitedOk

`func (o *MonitorGroup) GetIsQuotaUnlimitedOk() (*bool, bool)`

GetIsQuotaUnlimitedOk returns a tuple with the IsQuotaUnlimited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsQuotaUnlimited

`func (o *MonitorGroup) SetIsQuotaUnlimited(v bool)`

SetIsQuotaUnlimited sets IsQuotaUnlimited field to given value.

### HasIsQuotaUnlimited

`func (o *MonitorGroup) HasIsQuotaUnlimited() bool`

HasIsQuotaUnlimited returns a boolean if a field has been set.

### GetBasicMonitorQuota

`func (o *MonitorGroup) GetBasicMonitorQuota() int32`

GetBasicMonitorQuota returns the BasicMonitorQuota field if non-nil, zero value otherwise.

### GetBasicMonitorQuotaOk

`func (o *MonitorGroup) GetBasicMonitorQuotaOk() (*int32, bool)`

GetBasicMonitorQuotaOk returns a tuple with the BasicMonitorQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasicMonitorQuota

`func (o *MonitorGroup) SetBasicMonitorQuota(v int32)`

SetBasicMonitorQuota sets BasicMonitorQuota field to given value.

### HasBasicMonitorQuota

`func (o *MonitorGroup) HasBasicMonitorQuota() bool`

HasBasicMonitorQuota returns a boolean if a field has been set.

### GetUsedBasicMonitorQuota

`func (o *MonitorGroup) GetUsedBasicMonitorQuota() int32`

GetUsedBasicMonitorQuota returns the UsedBasicMonitorQuota field if non-nil, zero value otherwise.

### GetUsedBasicMonitorQuotaOk

`func (o *MonitorGroup) GetUsedBasicMonitorQuotaOk() (*int32, bool)`

GetUsedBasicMonitorQuotaOk returns a tuple with the UsedBasicMonitorQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedBasicMonitorQuota

`func (o *MonitorGroup) SetUsedBasicMonitorQuota(v int32)`

SetUsedBasicMonitorQuota sets UsedBasicMonitorQuota field to given value.

### HasUsedBasicMonitorQuota

`func (o *MonitorGroup) HasUsedBasicMonitorQuota() bool`

HasUsedBasicMonitorQuota returns a boolean if a field has been set.

### GetBrowserMonitorQuota

`func (o *MonitorGroup) GetBrowserMonitorQuota() int32`

GetBrowserMonitorQuota returns the BrowserMonitorQuota field if non-nil, zero value otherwise.

### GetBrowserMonitorQuotaOk

`func (o *MonitorGroup) GetBrowserMonitorQuotaOk() (*int32, bool)`

GetBrowserMonitorQuotaOk returns a tuple with the BrowserMonitorQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowserMonitorQuota

`func (o *MonitorGroup) SetBrowserMonitorQuota(v int32)`

SetBrowserMonitorQuota sets BrowserMonitorQuota field to given value.

### HasBrowserMonitorQuota

`func (o *MonitorGroup) HasBrowserMonitorQuota() bool`

HasBrowserMonitorQuota returns a boolean if a field has been set.

### GetUsedBrowserMonitorQuota

`func (o *MonitorGroup) GetUsedBrowserMonitorQuota() int32`

GetUsedBrowserMonitorQuota returns the UsedBrowserMonitorQuota field if non-nil, zero value otherwise.

### GetUsedBrowserMonitorQuotaOk

`func (o *MonitorGroup) GetUsedBrowserMonitorQuotaOk() (*int32, bool)`

GetUsedBrowserMonitorQuotaOk returns a tuple with the UsedBrowserMonitorQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedBrowserMonitorQuota

`func (o *MonitorGroup) SetUsedBrowserMonitorQuota(v int32)`

SetUsedBrowserMonitorQuota sets UsedBrowserMonitorQuota field to given value.

### HasUsedBrowserMonitorQuota

`func (o *MonitorGroup) HasUsedBrowserMonitorQuota() bool`

HasUsedBrowserMonitorQuota returns a boolean if a field has been set.

### GetTransactionMonitorQuota

`func (o *MonitorGroup) GetTransactionMonitorQuota() int32`

GetTransactionMonitorQuota returns the TransactionMonitorQuota field if non-nil, zero value otherwise.

### GetTransactionMonitorQuotaOk

`func (o *MonitorGroup) GetTransactionMonitorQuotaOk() (*int32, bool)`

GetTransactionMonitorQuotaOk returns a tuple with the TransactionMonitorQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionMonitorQuota

`func (o *MonitorGroup) SetTransactionMonitorQuota(v int32)`

SetTransactionMonitorQuota sets TransactionMonitorQuota field to given value.

### HasTransactionMonitorQuota

`func (o *MonitorGroup) HasTransactionMonitorQuota() bool`

HasTransactionMonitorQuota returns a boolean if a field has been set.

### GetUsedTransactionMonitorQuota

`func (o *MonitorGroup) GetUsedTransactionMonitorQuota() int32`

GetUsedTransactionMonitorQuota returns the UsedTransactionMonitorQuota field if non-nil, zero value otherwise.

### GetUsedTransactionMonitorQuotaOk

`func (o *MonitorGroup) GetUsedTransactionMonitorQuotaOk() (*int32, bool)`

GetUsedTransactionMonitorQuotaOk returns a tuple with the UsedTransactionMonitorQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedTransactionMonitorQuota

`func (o *MonitorGroup) SetUsedTransactionMonitorQuota(v int32)`

SetUsedTransactionMonitorQuota sets UsedTransactionMonitorQuota field to given value.

### HasUsedTransactionMonitorQuota

`func (o *MonitorGroup) HasUsedTransactionMonitorQuota() bool`

HasUsedTransactionMonitorQuota returns a boolean if a field has been set.

### GetApiMonitorQuota

`func (o *MonitorGroup) GetApiMonitorQuota() int32`

GetApiMonitorQuota returns the ApiMonitorQuota field if non-nil, zero value otherwise.

### GetApiMonitorQuotaOk

`func (o *MonitorGroup) GetApiMonitorQuotaOk() (*int32, bool)`

GetApiMonitorQuotaOk returns a tuple with the ApiMonitorQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiMonitorQuota

`func (o *MonitorGroup) SetApiMonitorQuota(v int32)`

SetApiMonitorQuota sets ApiMonitorQuota field to given value.

### HasApiMonitorQuota

`func (o *MonitorGroup) HasApiMonitorQuota() bool`

HasApiMonitorQuota returns a boolean if a field has been set.

### GetUsedApiMonitorQuota

`func (o *MonitorGroup) GetUsedApiMonitorQuota() int32`

GetUsedApiMonitorQuota returns the UsedApiMonitorQuota field if non-nil, zero value otherwise.

### GetUsedApiMonitorQuotaOk

`func (o *MonitorGroup) GetUsedApiMonitorQuotaOk() (*int32, bool)`

GetUsedApiMonitorQuotaOk returns a tuple with the UsedApiMonitorQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedApiMonitorQuota

`func (o *MonitorGroup) SetUsedApiMonitorQuota(v int32)`

SetUsedApiMonitorQuota sets UsedApiMonitorQuota field to given value.

### HasUsedApiMonitorQuota

`func (o *MonitorGroup) HasUsedApiMonitorQuota() bool`

HasUsedApiMonitorQuota returns a boolean if a field has been set.

### GetUnifiedCreditsQuota

`func (o *MonitorGroup) GetUnifiedCreditsQuota() int32`

GetUnifiedCreditsQuota returns the UnifiedCreditsQuota field if non-nil, zero value otherwise.

### GetUnifiedCreditsQuotaOk

`func (o *MonitorGroup) GetUnifiedCreditsQuotaOk() (*int32, bool)`

GetUnifiedCreditsQuotaOk returns a tuple with the UnifiedCreditsQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnifiedCreditsQuota

`func (o *MonitorGroup) SetUnifiedCreditsQuota(v int32)`

SetUnifiedCreditsQuota sets UnifiedCreditsQuota field to given value.

### HasUnifiedCreditsQuota

`func (o *MonitorGroup) HasUnifiedCreditsQuota() bool`

HasUnifiedCreditsQuota returns a boolean if a field has been set.

### GetUsedUnifiedCreditsQuota

`func (o *MonitorGroup) GetUsedUnifiedCreditsQuota() int32`

GetUsedUnifiedCreditsQuota returns the UsedUnifiedCreditsQuota field if non-nil, zero value otherwise.

### GetUsedUnifiedCreditsQuotaOk

`func (o *MonitorGroup) GetUsedUnifiedCreditsQuotaOk() (*int32, bool)`

GetUsedUnifiedCreditsQuotaOk returns a tuple with the UsedUnifiedCreditsQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedUnifiedCreditsQuota

`func (o *MonitorGroup) SetUsedUnifiedCreditsQuota(v int32)`

SetUsedUnifiedCreditsQuota sets UsedUnifiedCreditsQuota field to given value.

### HasUsedUnifiedCreditsQuota

`func (o *MonitorGroup) HasUsedUnifiedCreditsQuota() bool`

HasUsedUnifiedCreditsQuota returns a boolean if a field has been set.

### GetClassicQuota

`func (o *MonitorGroup) GetClassicQuota() int32`

GetClassicQuota returns the ClassicQuota field if non-nil, zero value otherwise.

### GetClassicQuotaOk

`func (o *MonitorGroup) GetClassicQuotaOk() (*int32, bool)`

GetClassicQuotaOk returns a tuple with the ClassicQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClassicQuota

`func (o *MonitorGroup) SetClassicQuota(v int32)`

SetClassicQuota sets ClassicQuota field to given value.

### HasClassicQuota

`func (o *MonitorGroup) HasClassicQuota() bool`

HasClassicQuota returns a boolean if a field has been set.

### GetUsedClassicQuota

`func (o *MonitorGroup) GetUsedClassicQuota() int32`

GetUsedClassicQuota returns the UsedClassicQuota field if non-nil, zero value otherwise.

### GetUsedClassicQuotaOk

`func (o *MonitorGroup) GetUsedClassicQuotaOk() (*int32, bool)`

GetUsedClassicQuotaOk returns a tuple with the UsedClassicQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedClassicQuota

`func (o *MonitorGroup) SetUsedClassicQuota(v int32)`

SetUsedClassicQuota sets UsedClassicQuota field to given value.

### HasUsedClassicQuota

`func (o *MonitorGroup) HasUsedClassicQuota() bool`

HasUsedClassicQuota returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


