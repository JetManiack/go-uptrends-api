package uptrends

import (
	openapiclient "github.com/JetManiack/go-uptrends-api"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestUtils_PtrHelpers(t *testing.T) {
	assert.Equal(t, true, *openapiclient.PtrBool(true))
	assert.Equal(t, 123, *openapiclient.PtrInt(123))
	assert.Equal(t, int32(123), *openapiclient.PtrInt32(123))
	assert.Equal(t, int64(123), *openapiclient.PtrInt64(123))
	assert.Equal(t, float32(12.3), *openapiclient.PtrFloat32(12.3))
	assert.Equal(t, 12.3, *openapiclient.PtrFloat64(12.3))
	assert.Equal(t, "test", *openapiclient.PtrString("test"))
	now := time.Now()
	assert.Equal(t, now, *openapiclient.PtrTime(now))
}

func TestUtils_NullableString(t *testing.T) {
	ns := openapiclient.NewNullableString(openapiclient.PtrString("test"))
	assert.True(t, ns.IsSet())
	assert.Equal(t, "test", *ns.Get())

	ns.Unset()
	assert.False(t, ns.IsSet())
	assert.Nil(t, ns.Get())

	ns.Set(openapiclient.PtrString("new"))
	assert.True(t, ns.IsSet())
	assert.Equal(t, "new", *ns.Get())
}

func TestUtils_IsNil(t *testing.T) {
	assert.True(t, openapiclient.IsNil(nil))
	var p *int
	assert.True(t, openapiclient.IsNil(p))
	v := 123
	assert.False(t, openapiclient.IsNil(v))
	assert.False(t, openapiclient.IsNil(&v))
}
