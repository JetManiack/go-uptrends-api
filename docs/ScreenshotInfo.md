# ScreenshotInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StepOrdinal** | **int32** | The transaction step to which the screenshot belongs. For FPC all screenshots will be in step 1. | 
**Timestamp** | **int32** | Timestamp in milliseconds relative to the start of the filmstrip | 
**Data** | Pointer to **string** | Base64 encoded .png file | [optional] 

## Methods

### NewScreenshotInfo

`func NewScreenshotInfo(stepOrdinal int32, timestamp int32, ) *ScreenshotInfo`

NewScreenshotInfo instantiates a new ScreenshotInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScreenshotInfoWithDefaults

`func NewScreenshotInfoWithDefaults() *ScreenshotInfo`

NewScreenshotInfoWithDefaults instantiates a new ScreenshotInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStepOrdinal

`func (o *ScreenshotInfo) GetStepOrdinal() int32`

GetStepOrdinal returns the StepOrdinal field if non-nil, zero value otherwise.

### GetStepOrdinalOk

`func (o *ScreenshotInfo) GetStepOrdinalOk() (*int32, bool)`

GetStepOrdinalOk returns a tuple with the StepOrdinal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepOrdinal

`func (o *ScreenshotInfo) SetStepOrdinal(v int32)`

SetStepOrdinal sets StepOrdinal field to given value.


### GetTimestamp

`func (o *ScreenshotInfo) GetTimestamp() int32`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *ScreenshotInfo) GetTimestampOk() (*int32, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *ScreenshotInfo) SetTimestamp(v int32)`

SetTimestamp sets Timestamp field to given value.


### GetData

`func (o *ScreenshotInfo) GetData() string`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ScreenshotInfo) GetDataOk() (*string, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ScreenshotInfo) SetData(v string)`

SetData sets Data field to given value.

### HasData

`func (o *ScreenshotInfo) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


