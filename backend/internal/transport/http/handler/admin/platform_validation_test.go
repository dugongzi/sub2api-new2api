package admin

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/stretchr/testify/require"
)

func TestPlatformValidationTagsRegistered(t *testing.T) {
	type groupReq struct {
		Platform string `binding:"omitempty,group_platform"`
	}
	type concreteReq struct {
		Platform string `binding:"required,concrete_platform"`
	}

	require.NoError(t, binding.Validator.ValidateStruct(&groupReq{Platform: "anthropic"}))
	require.NoError(t, binding.Validator.ValidateStruct(&groupReq{Platform: "composite"}))
	require.NoError(t, binding.Validator.ValidateStruct(&groupReq{}))
	require.Error(t, binding.Validator.ValidateStruct(&groupReq{Platform: "unknown"}))

	require.NoError(t, binding.Validator.ValidateStruct(&concreteReq{Platform: "openai"}))
	require.NoError(t, binding.Validator.ValidateStruct(&concreteReq{Platform: "multimodal"}))
	require.Error(t, binding.Validator.ValidateStruct(&concreteReq{Platform: "composite"}))
	require.Error(t, binding.Validator.ValidateStruct(&concreteReq{Platform: "unknown"}))
}
