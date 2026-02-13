# FilmstripInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Screenshots** | Pointer to [**[]ScreenshotInfo**](ScreenshotInfo.md) | Metrics for describing the load cycle of the entire web page. Includes CoreWebVitals and other related metrics. | [optional] 

## Methods

### NewFilmstripInfo

`func NewFilmstripInfo() *FilmstripInfo`

NewFilmstripInfo instantiates a new FilmstripInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFilmstripInfoWithDefaults

`func NewFilmstripInfoWithDefaults() *FilmstripInfo`

NewFilmstripInfoWithDefaults instantiates a new FilmstripInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScreenshots

`func (o *FilmstripInfo) GetScreenshots() []ScreenshotInfo`

GetScreenshots returns the Screenshots field if non-nil, zero value otherwise.

### GetScreenshotsOk

`func (o *FilmstripInfo) GetScreenshotsOk() (*[]ScreenshotInfo, bool)`

GetScreenshotsOk returns a tuple with the Screenshots field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScreenshots

`func (o *FilmstripInfo) SetScreenshots(v []ScreenshotInfo)`

SetScreenshots sets Screenshots field to given value.

### HasScreenshots

`func (o *FilmstripInfo) HasScreenshots() bool`

HasScreenshots returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


