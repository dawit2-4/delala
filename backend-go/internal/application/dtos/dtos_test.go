package dtos

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Description is optional on create and update (empty accepted, including
// clearing an existing description with "").
func TestPropertyDescriptionOptional(t *testing.T) {
	validate := binding.Validator

	create := CreatePropertyRequest{
		Title:        "Nice villa in Bole",
		Description:  "",
		PropertyType: "VILLA",
		PriceEtb:     8500000,
		Location:     "Bole, Addis Ababa",
		Neighborhood: "Bole",
		City:         "Addis Ababa",
		AreaSqm:      180,
	}
	require.NoError(t, validate.ValidateStruct(&create))

	short := create
	short.Description = "short"
	assert.NoError(t, validate.ValidateStruct(&short))

	empty := ""
	update := UpdatePropertyRequest{Description: &empty}
	assert.NoError(t, validate.ValidateStruct(&update))

	// Other required fields still enforced.
	invalid := create
	invalid.Title = ""
	assert.Error(t, validate.ValidateStruct(&invalid))
}
