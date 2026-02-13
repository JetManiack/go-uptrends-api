# FormPart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | [**FormPartType**](FormPartType.md) |  | 
**Key** | Pointer to **string** |  | [optional] 
**Value** | Pointer to **string** |  | [optional] 

## Methods

### NewFormPart

`func NewFormPart(type_ FormPartType, ) *FormPart`

NewFormPart instantiates a new FormPart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFormPartWithDefaults

`func NewFormPartWithDefaults() *FormPart`

NewFormPartWithDefaults instantiates a new FormPart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *FormPart) GetType() FormPartType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FormPart) GetTypeOk() (*FormPartType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FormPart) SetType(v FormPartType)`

SetType sets Type field to given value.


### GetKey

`func (o *FormPart) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *FormPart) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *FormPart) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *FormPart) HasKey() bool`

HasKey returns a boolean if a field has been set.

### GetValue

`func (o *FormPart) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *FormPart) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *FormPart) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *FormPart) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


