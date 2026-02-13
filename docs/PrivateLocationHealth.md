# PrivateLocationHealth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | [**PrivateLocationHealthStatus**](PrivateLocationHealthStatus.md) |  | 
**Errors** | Pointer to [**[]PrivateLocationHealthIssue**](PrivateLocationHealthIssue.md) |  | [optional] 
**Warnings** | Pointer to [**[]PrivateLocationHealthIssue**](PrivateLocationHealthIssue.md) |  | [optional] 

## Methods

### NewPrivateLocationHealth

`func NewPrivateLocationHealth(status PrivateLocationHealthStatus, ) *PrivateLocationHealth`

NewPrivateLocationHealth instantiates a new PrivateLocationHealth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPrivateLocationHealthWithDefaults

`func NewPrivateLocationHealthWithDefaults() *PrivateLocationHealth`

NewPrivateLocationHealthWithDefaults instantiates a new PrivateLocationHealth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *PrivateLocationHealth) GetStatus() PrivateLocationHealthStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PrivateLocationHealth) GetStatusOk() (*PrivateLocationHealthStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PrivateLocationHealth) SetStatus(v PrivateLocationHealthStatus)`

SetStatus sets Status field to given value.


### GetErrors

`func (o *PrivateLocationHealth) GetErrors() []PrivateLocationHealthIssue`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *PrivateLocationHealth) GetErrorsOk() (*[]PrivateLocationHealthIssue, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *PrivateLocationHealth) SetErrors(v []PrivateLocationHealthIssue)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *PrivateLocationHealth) HasErrors() bool`

HasErrors returns a boolean if a field has been set.

### GetWarnings

`func (o *PrivateLocationHealth) GetWarnings() []PrivateLocationHealthIssue`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *PrivateLocationHealth) GetWarningsOk() (*[]PrivateLocationHealthIssue, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *PrivateLocationHealth) SetWarnings(v []PrivateLocationHealthIssue)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *PrivateLocationHealth) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


