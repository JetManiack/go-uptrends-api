# PrivateLocationHealthIssue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IssueType** | [**PrivateLocationHealthIssueType**](PrivateLocationHealthIssueType.md) |  | 
**Message** | Pointer to **string** |  | [optional] 
**KnowledgeBaseUrl** | Pointer to **string** |  | [optional] 

## Methods

### NewPrivateLocationHealthIssue

`func NewPrivateLocationHealthIssue(issueType PrivateLocationHealthIssueType, ) *PrivateLocationHealthIssue`

NewPrivateLocationHealthIssue instantiates a new PrivateLocationHealthIssue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPrivateLocationHealthIssueWithDefaults

`func NewPrivateLocationHealthIssueWithDefaults() *PrivateLocationHealthIssue`

NewPrivateLocationHealthIssueWithDefaults instantiates a new PrivateLocationHealthIssue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIssueType

`func (o *PrivateLocationHealthIssue) GetIssueType() PrivateLocationHealthIssueType`

GetIssueType returns the IssueType field if non-nil, zero value otherwise.

### GetIssueTypeOk

`func (o *PrivateLocationHealthIssue) GetIssueTypeOk() (*PrivateLocationHealthIssueType, bool)`

GetIssueTypeOk returns a tuple with the IssueType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssueType

`func (o *PrivateLocationHealthIssue) SetIssueType(v PrivateLocationHealthIssueType)`

SetIssueType sets IssueType field to given value.


### GetMessage

`func (o *PrivateLocationHealthIssue) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *PrivateLocationHealthIssue) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *PrivateLocationHealthIssue) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *PrivateLocationHealthIssue) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetKnowledgeBaseUrl

`func (o *PrivateLocationHealthIssue) GetKnowledgeBaseUrl() string`

GetKnowledgeBaseUrl returns the KnowledgeBaseUrl field if non-nil, zero value otherwise.

### GetKnowledgeBaseUrlOk

`func (o *PrivateLocationHealthIssue) GetKnowledgeBaseUrlOk() (*string, bool)`

GetKnowledgeBaseUrlOk returns a tuple with the KnowledgeBaseUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKnowledgeBaseUrl

`func (o *PrivateLocationHealthIssue) SetKnowledgeBaseUrl(v string)`

SetKnowledgeBaseUrl sets KnowledgeBaseUrl field to given value.

### HasKnowledgeBaseUrl

`func (o *PrivateLocationHealthIssue) HasKnowledgeBaseUrl() bool`

HasKnowledgeBaseUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


