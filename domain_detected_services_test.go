package zerobouncego

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
)

// docsValidateWithDomainInfoExample is a /v2/validate answer to domain_info=true
// with await=true (shape from a live response, address changed, lists trimmed).
const docsValidateWithDomainInfoExample = `{
	"address": "support@example.com",
	"status": "invalid",
	"sub_status": "mailbox_not_found",
	"free_email": false,
	"catchall_domain": true,
	"did_you_mean": null,
	"account": "support",
	"domain": "example.com",
	"domain_age_days": "6995",
	"smtp_provider": "microsoft",
	"mx_found": "true",
	"mx_record": "mx.example.com",
	"firstname": null,
	"lastname": null,
	"gender": null,
	"country": null,
	"region": null,
	"city": null,
	"zipcode": null,
	"processed_at": "2026-12-03 17:54:06.369",
	"domain_website_exists": "true",
	"domain_registrant_company_name": "not_found",
	"domain_detected_services": {
		"integrations": [{"name": "Shopify", "key": "shopify", "category": "Sales & Marketing"}],
		"services": [{"name": "Adobe (Creative Cloud / IDP)", "key": "adobe", "category": "Productivity & Collaboration"}]
	}
}`

func TestValidateResponseParsesDomainDetectedServices(t *testing.T) {
	var full ValidateResponse
	assert.NoError(t, json.Unmarshal([]byte(docsValidateWithDomainInfoExample), &full))
	if assert.NotNil(t, full.DomainDetectedServices) {
		assert.Equal(t, []DetectedService{{Name: "Shopify", Key: "shopify", Category: "Sales & Marketing"}}, full.DomainDetectedServices.Integrations)
		assert.Equal(t, []DetectedService{{Name: "Adobe (Creative Cloud / IDP)", Key: "adobe", Category: "Productivity & Collaboration"}}, full.DomainDetectedServices.Services)
	}

	var empty ValidateResponse
	assert.NoError(t, json.Unmarshal([]byte(`{"address":"a@example.com","status":"valid","domain_detected_services":{"integrations":[],"services":[]}}`), &empty))
	if assert.NotNil(t, empty.DomainDetectedServices) {
		assert.Empty(t, empty.DomainDetectedServices.Integrations)
		assert.Empty(t, empty.DomainDetectedServices.Services)
	}

	var null ValidateResponse
	assert.NoError(t, json.Unmarshal([]byte(`{"address":"a@example.com","status":"valid","domain_detected_services":null}`), &null))
	assert.Nil(t, null.DomainDetectedServices)

	var absent ValidateResponse
	assert.NoError(t, json.Unmarshal([]byte(`{"address":"a@example.com","status":"valid"}`), &absent))
	assert.Nil(t, absent.DomainDetectedServices)

	var batch ValidateBatchResponse
	assert.NoError(t, json.Unmarshal([]byte(`{"email_batch":[`+docsValidateWithDomainInfoExample+`],"errors":[]}`), &batch))
	assert.NotNil(t, batch.EmailBatch[0].DomainDetectedServices)
}

func TestValidateSendsAwaitOnlyWhenSetOnGetAndPost(t *testing.T) {
	Initialize("mock_key")
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	var got url.Values
	body := `{"address":"a@example.com","status":"valid","sub_status":""}`
	httpmock.RegisterResponder("GET", `=~^(.*)`+ENDPOINT_VALIDATE+`(.*)\z`, func(req *http.Request) (*http.Response, error) {
		got = req.URL.Query()
		return httpmock.NewStringResponse(200, body), nil
	})
	httpmock.RegisterResponder("POST", `=~^(.*)`+ENDPOINT_VALIDATE+`\z`, func(req *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(req.Body)
		got, _ = url.ParseQuery(string(raw))
		return httpmock.NewStringResponse(200, body), nil
	})

	yes, no := true, false
	for _, post := range []bool{false, true} {
		got = nil
		_, err := ValidateWithOptions("a@example.com", ValidateOptions{UsePost: post})
		assert.NoError(t, err)
		_, present := got["await"]
		assert.False(t, present, "post=%v: await must be absent when unset", post)

		for want, value := range map[string]*bool{"true": &yes, "false": &no} {
			got = nil
			_, err := ValidateWithOptions("a@example.com", ValidateOptions{DomainInfo: &yes, AwaitDomainInfo: value, UsePost: post})
			assert.NoError(t, err)
			assert.Equal(t, want, got.Get("await"), "post=%v", post)
			assert.Equal(t, "true", got.Get("domain_info"))
		}
	}
}

// Batch never sends await: its options type has no such field, and the body
// of a batch call carries none.
func TestValidateBatchNeverSendsAwait(t *testing.T) {
	Initialize("mock_key")
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	var raw []byte
	httpmock.RegisterResponder("POST", `=~^(.*)`+ENDPOINT_BATCH_VALIDATE+`\z`, func(req *http.Request) (*http.Response, error) {
		raw, _ = io.ReadAll(req.Body)
		return httpmock.NewStringResponse(200, `{"email_batch":[],"errors":[]}`), nil
	})
	yes := true
	_, err := ValidateBatchWithOptions([]EmailToValidate{{EmailAddress: "a@example.com"}}, &ValidateBatchOptions{ActivityData: &yes})
	assert.NoError(t, err)
	assert.False(t, strings.Contains(string(raw), "await"), string(raw))
}

func TestDomainDetectedServicesPrintsEntriesNotAddress(t *testing.T) {
	var full ValidateResponse
	assert.NoError(t, json.Unmarshal([]byte(docsValidateWithDomainInfoExample), &full))
	for _, verb := range []string{"%v", "%+v"} {
		out := fmt.Sprintf(verb, full)
		for _, want := range []string{"Shopify", "shopify", "Sales & Marketing", "Adobe (Creative Cloud / IDP)", "Productivity & Collaboration"} {
			assert.Contains(t, out, want, verb)
		}
		assert.NotContains(t, out, "0x", verb)
	}

	var absent ValidateResponse
	assert.NotPanics(t, func() { _ = fmt.Sprintf("%+v", absent) })
	var nilServices *DomainDetectedServices
	assert.Equal(t, "<nil>", fmt.Sprintf("%v", nilServices))
	assert.Contains(t, fmt.Sprintf("%+v", absent), "DomainDetectedServices:<nil>")
}
