# NewsletterSubscription

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FeatureUpdates** | **bool** | Subscribe to feature updates | 
**CheckpointUpdates** | **bool** | Subscribe to checkpoint updates | 

## Methods

### NewNewsletterSubscription

`func NewNewsletterSubscription(featureUpdates bool, checkpointUpdates bool, ) *NewsletterSubscription`

NewNewsletterSubscription instantiates a new NewsletterSubscription object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewsletterSubscriptionWithDefaults

`func NewNewsletterSubscriptionWithDefaults() *NewsletterSubscription`

NewNewsletterSubscriptionWithDefaults instantiates a new NewsletterSubscription object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFeatureUpdates

`func (o *NewsletterSubscription) GetFeatureUpdates() bool`

GetFeatureUpdates returns the FeatureUpdates field if non-nil, zero value otherwise.

### GetFeatureUpdatesOk

`func (o *NewsletterSubscription) GetFeatureUpdatesOk() (*bool, bool)`

GetFeatureUpdatesOk returns a tuple with the FeatureUpdates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatureUpdates

`func (o *NewsletterSubscription) SetFeatureUpdates(v bool)`

SetFeatureUpdates sets FeatureUpdates field to given value.


### GetCheckpointUpdates

`func (o *NewsletterSubscription) GetCheckpointUpdates() bool`

GetCheckpointUpdates returns the CheckpointUpdates field if non-nil, zero value otherwise.

### GetCheckpointUpdatesOk

`func (o *NewsletterSubscription) GetCheckpointUpdatesOk() (*bool, bool)`

GetCheckpointUpdatesOk returns a tuple with the CheckpointUpdates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckpointUpdates

`func (o *NewsletterSubscription) SetCheckpointUpdates(v bool)`

SetCheckpointUpdates sets CheckpointUpdates field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


