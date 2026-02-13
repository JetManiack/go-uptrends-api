package uptrends

import (
	"encoding/json"
	openapiclient "github.com/JetManiack/go-uptrends-api"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestModel_AccountSettings(t *testing.T) {
	obj := openapiclient.NewAccountSettings(100)
	assert.Equal(t, int32(100), obj.GetTimezoneId())

	obj.SetTimezoneId(200)
	assert.Equal(t, int32(200), obj.GetTimezoneId())

	val, ok := obj.GetTimezoneIdOk()
	assert.True(t, ok)
	assert.Equal(t, int32(200), *val)

	data, err := json.Marshal(obj)
	assert.Nil(t, err)
	assert.Contains(t, string(data), `"TimezoneId":200`)

	var obj2 openapiclient.AccountSettings
	err = json.Unmarshal(data, &obj2)
	assert.Nil(t, err)
	assert.Equal(t, int32(200), obj2.GetTimezoneId())
}

func TestModel_NullableAccountSettings(t *testing.T) {
	obj := openapiclient.NewAccountSettings(100)
	n := openapiclient.NewNullableAccountSettings(obj)
	assert.True(t, n.IsSet())
	assert.Equal(t, obj, n.Get())

	n.Unset()
	assert.False(t, n.IsSet())
	assert.Nil(t, n.Get())

	n.Set(obj)
	assert.True(t, n.IsSet())
}
