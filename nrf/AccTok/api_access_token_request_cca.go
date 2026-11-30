// Hand-written, not generated: kept across regeneration by hack/oss-overlay.

package AccTok

// SetClientCredentialsAssertion sets the client credentials assertion (CCA) sent in the
// 3gpp-Sbi-Client-Credentials header (3GPP TS 29.500 clause 5.2.3.2.11). It keeps the name
// used before the header was generated from the spec as Var3gppSbiClientCredentials.
func (r *AccessTokenRequestRequest) SetClientCredentialsAssertion(assertion string) {
	r.SetVar3gppSbiClientCredentials(assertion)
}
