# OpenTelemetryConnectionSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Url** | Pointer to **string** |  | [optional] 
**Protocol** | Pointer to [**OtlpProtocol**](OtlpProtocol.md) |  | [optional] 
**Headers** | Pointer to **map[string]string** |  | [optional] 
**TimeoutMs** | Pointer to **int32** |  | [optional] 
**MaxMessageAgeInHours** | Pointer to **int32** |  | [optional] 
**UseCompression** | Pointer to **bool** |  | [optional] 
**Username** | Pointer to **string** |  | [optional] 
**Password** | Pointer to **string** |  | [optional] 
**CustomAppSiteRoot** | Pointer to **string** |  | [optional] 

## Methods

### NewOpenTelemetryConnectionSettings

`func NewOpenTelemetryConnectionSettings() *OpenTelemetryConnectionSettings`

NewOpenTelemetryConnectionSettings instantiates a new OpenTelemetryConnectionSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryConnectionSettingsWithDefaults

`func NewOpenTelemetryConnectionSettingsWithDefaults() *OpenTelemetryConnectionSettings`

NewOpenTelemetryConnectionSettingsWithDefaults instantiates a new OpenTelemetryConnectionSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OpenTelemetryConnectionSettings) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpenTelemetryConnectionSettings) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpenTelemetryConnectionSettings) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OpenTelemetryConnectionSettings) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *OpenTelemetryConnectionSettings) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpenTelemetryConnectionSettings) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpenTelemetryConnectionSettings) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OpenTelemetryConnectionSettings) HasName() bool`

HasName returns a boolean if a field has been set.

### GetUrl

`func (o *OpenTelemetryConnectionSettings) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *OpenTelemetryConnectionSettings) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *OpenTelemetryConnectionSettings) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *OpenTelemetryConnectionSettings) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetProtocol

`func (o *OpenTelemetryConnectionSettings) GetProtocol() OtlpProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *OpenTelemetryConnectionSettings) GetProtocolOk() (*OtlpProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *OpenTelemetryConnectionSettings) SetProtocol(v OtlpProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *OpenTelemetryConnectionSettings) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetHeaders

`func (o *OpenTelemetryConnectionSettings) GetHeaders() map[string]string`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *OpenTelemetryConnectionSettings) GetHeadersOk() (*map[string]string, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *OpenTelemetryConnectionSettings) SetHeaders(v map[string]string)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *OpenTelemetryConnectionSettings) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.

### GetTimeoutMs

`func (o *OpenTelemetryConnectionSettings) GetTimeoutMs() int32`

GetTimeoutMs returns the TimeoutMs field if non-nil, zero value otherwise.

### GetTimeoutMsOk

`func (o *OpenTelemetryConnectionSettings) GetTimeoutMsOk() (*int32, bool)`

GetTimeoutMsOk returns a tuple with the TimeoutMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutMs

`func (o *OpenTelemetryConnectionSettings) SetTimeoutMs(v int32)`

SetTimeoutMs sets TimeoutMs field to given value.

### HasTimeoutMs

`func (o *OpenTelemetryConnectionSettings) HasTimeoutMs() bool`

HasTimeoutMs returns a boolean if a field has been set.

### GetMaxMessageAgeInHours

`func (o *OpenTelemetryConnectionSettings) GetMaxMessageAgeInHours() int32`

GetMaxMessageAgeInHours returns the MaxMessageAgeInHours field if non-nil, zero value otherwise.

### GetMaxMessageAgeInHoursOk

`func (o *OpenTelemetryConnectionSettings) GetMaxMessageAgeInHoursOk() (*int32, bool)`

GetMaxMessageAgeInHoursOk returns a tuple with the MaxMessageAgeInHours field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMessageAgeInHours

`func (o *OpenTelemetryConnectionSettings) SetMaxMessageAgeInHours(v int32)`

SetMaxMessageAgeInHours sets MaxMessageAgeInHours field to given value.

### HasMaxMessageAgeInHours

`func (o *OpenTelemetryConnectionSettings) HasMaxMessageAgeInHours() bool`

HasMaxMessageAgeInHours returns a boolean if a field has been set.

### GetUseCompression

`func (o *OpenTelemetryConnectionSettings) GetUseCompression() bool`

GetUseCompression returns the UseCompression field if non-nil, zero value otherwise.

### GetUseCompressionOk

`func (o *OpenTelemetryConnectionSettings) GetUseCompressionOk() (*bool, bool)`

GetUseCompressionOk returns a tuple with the UseCompression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseCompression

`func (o *OpenTelemetryConnectionSettings) SetUseCompression(v bool)`

SetUseCompression sets UseCompression field to given value.

### HasUseCompression

`func (o *OpenTelemetryConnectionSettings) HasUseCompression() bool`

HasUseCompression returns a boolean if a field has been set.

### GetUsername

`func (o *OpenTelemetryConnectionSettings) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *OpenTelemetryConnectionSettings) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *OpenTelemetryConnectionSettings) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *OpenTelemetryConnectionSettings) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetPassword

`func (o *OpenTelemetryConnectionSettings) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *OpenTelemetryConnectionSettings) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *OpenTelemetryConnectionSettings) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *OpenTelemetryConnectionSettings) HasPassword() bool`

HasPassword returns a boolean if a field has been set.

### GetCustomAppSiteRoot

`func (o *OpenTelemetryConnectionSettings) GetCustomAppSiteRoot() string`

GetCustomAppSiteRoot returns the CustomAppSiteRoot field if non-nil, zero value otherwise.

### GetCustomAppSiteRootOk

`func (o *OpenTelemetryConnectionSettings) GetCustomAppSiteRootOk() (*string, bool)`

GetCustomAppSiteRootOk returns a tuple with the CustomAppSiteRoot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomAppSiteRoot

`func (o *OpenTelemetryConnectionSettings) SetCustomAppSiteRoot(v string)`

SetCustomAppSiteRoot sets CustomAppSiteRoot field to given value.

### HasCustomAppSiteRoot

`func (o *OpenTelemetryConnectionSettings) HasCustomAppSiteRoot() bool`

HasCustomAppSiteRoot returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


