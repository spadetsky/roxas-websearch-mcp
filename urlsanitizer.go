package main

import (
	"net/url"
	"strings"
)

// trackingParams contains lowercase parameter names that should be stripped
var trackingParams = map[string]struct{}{
	// UTM parameters
	"utm_source":            {},
	"utm_medium":            {},
	"utm_campaign":          {},
	"utm_term":              {},
	"utm_content":           {},
	"utm_id":                {},
	"utm_expid":             {},
	"utm_source_platform":   {},
	"utm_creative_format":   {},
	"utm_marketing_tactic":  {},

	// Google Ads/Analytics
	"gclid":      {},
	"gclsrc":     {},
	"dclid":      {},
	"age-verified": {},
	"usqp":       {},
	"_ga":        {},
	"gdfms":      {},
	"gdftrk":     {},
	"gdffi":      {},

	// Microsoft
	"msclkid":    {},

	// Facebook
	"fbclid":            {},
	"fb_action_ids":     {},
	"fb_action_types":   {},
	"fb_source":         {},

	// Social
	"igshid":    {},
	"s_kwcid":   {},
	"li_fat_id": {},
	"_gl":       {},

	// HubSpot
	"__hstc":          {},
	"__hssc":          {},
	"__hsfp":          {},
	"hsa_acc":        {},
	"hsa_grp":        {},
	"hsa_cam":        {},
	"hsa_src":        {},
	"hsa_tgt":        {},
	"hsa_kw":         {},
	"hsa_mt":         {},
	"hsa_net":        {},
	"hsa_ver":        {},
	"hsCtaTracking":  {},
	"_hsenc":         {},
	"_hsmi":          {},

	// Mailchimp
	"mc_cid": {},
	"mc_eid": {},

	// Adobe
	"ef_id": {},

	// Affiliate/Referral
	"ref":         {},
	"source":      {},
	"campaign":    {},
	"affiliate":   {},
	"partner":     {},
	"aff_id":      {},
	"aff_sub":     {},
	"aff_click":   {},

	// Session/Persistence
	"sessionid":  {},
	"uid":        {},
	"user_id":    {},
	"visitor_id": {},
	"_bta_tid":   {},
	"_bta_c":     {},
	"trk_contact": {},
	"trk_msg":    {},
	"trk_module": {},
	"trk_sid":    {},

	// Other known tracking
	"mkwid":    {},
	"pcrid":    {},
	"_ke":      {},
	"_kx":      {},
	"cn-reloaded": {},
	"ao_noptimize": {},
	"epik":     {},
	"pp":       {},
	"gbraid":   {},
	"wbraid":   {},
	"ssp_iabi": {},
	"ssp_iaba": {},
	"gad":      {},
	"gad_source": {},
	"vgo_ee":   {},
	"redirect_log_mongo_id": {},
	"redirect_mongo_id":     {},
	"sb_referer_host":       {},
	"sscid":    {},
	"_bta_tc":  {},
	"_bta_p":   {},
}

// SanitizeURL removes tracking parameters from a URL while preserving
// the semantic content (scheme, host, path, and non-tracking query params).
// This reduces token waste in LLM contexts and keeps URLs readable.
func SanitizeURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return rawURL
	}

	// Build a set of params to remove (case-insensitive check)
	q := u.Query()
	paramsToRemove := make([]string, 0)

	for param := range q {
		if _, blocked := trackingParams[strings.ToLower(param)]; blocked {
			paramsToRemove = append(paramsToRemove, param)
		}
	}

	// Remove tracked params
	for _, param := range paramsToRemove {
		q.Del(param)
	}

	u.RawQuery = q.Encode()
	return u.String()
}