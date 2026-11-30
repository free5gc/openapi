# OSS overlay

The generated code in this repository (`models/` and the `<nf>/<service>/`
client directories) comes from the internal free5GC openapi generator. A few
OSS-only changes cannot be expressed in the spec or produced by that
generator, so `apply.sh` applies them after copying the generated code in.

## Regenerating

In the internal openapi repository (3GPP track only, no CMS):

```bash
RELEASE_VERSION=19 \
SPEC_REPO_URL=https://github.com/Alonza0314/5GC_APIs.git \
SPEC_REPO_REF=34c77033ad7c1e05e59401496c5caef46edc820b \
  bash pre-process-spec.sh
RELEASE_VERSION=19 SPEC_DESC=specDesc.oss.json bash batch_gen_3gpp.sh --skip-cms
```

Then in this repository:

```bash
hack/oss-overlay/apply.sh <internal-openapi>/generated
go build ./... && go test ./...
```

`apply.sh` replaces the generated directories and `models/`, keeps every
`*_test.go` in them and the files listed in `keep.txt`, rewrites the module
path, and runs `overlay.py`. Each overlay edit fails loudly when it cannot find
what it expects, so a change in the generator output shows up as an error
instead of a partly applied tree.

## What the overlay changes

3GPP content comes from the generator; the overlay only adds what is not 3GPP
(metrics, redirect policy, golang-jwt integration, a compatibility alias). Three
3GPP fixes are temporary exceptions, because the generator cannot produce them
yet: the `uint64` charging fields, the single-object `_links` decoding and
`PartialSuccessReports`. They are recorded in the internal repository's
`docs/known-generator-bugs.md`; drop them from the overlay once the generator
is fixed.

| Change | Where | Why | Kind |
|--------|-------|-----|------|
| `MetricsHook` field, `Metrics()` / `SetMetrics()` | every `configuration.go` | `openapi.Configuration` requires `Metrics()` for outbound SBI metrics | non-3GPP |
| `redirectPolicy`, `RedirectPolicy()` / `SetRedirectPolicy()` | `upf/EvtExpos/configuration.go` | opt-in redirect rejection (`openapi.RedirectPolicyProvider`) | non-3GPP |
| `iss`, `sub`, `aud`, `exp`, `iat` replaced by embedded `jwt.RegisteredClaims` | `Nrf_AccTok_AccessTokenClaims` | the `oauth` package signs and parses the claims with golang-jwt | non-3GPP |
| `PartialSuccessReports` field | `CreateSMPolicySmPolicyUpdateNotificationResponse200` | the 200 response is a UeCampingRep or an array of PartialSuccessReport | 3GPP, temporary |
| `int32` → `uint64` for the fields in `uint64-fields.json` | charging models | TS 29.571 `Uint64`; the generator maps an integer without format to `int32` | 3GPP, temporary |

Hand-written files that live inside generated directories (listed in
`keep.txt`):

- `models/model_ausf_ueau_ue_authentication_ctx_links.go` (3GPP, temporary):
  accepts a single Link as well as an array of Links in `_links`.
- `models/model_create_sm_policy_sm_policy_update_notification_response200_partial.go`
  (3GPP, temporary): JSON encoding and validation for `PartialSuccessReports`.
- `nrf/AccTok/api_access_token_request_cca.go` (non-3GPP): keeps
  `SetClientCredentialsAssertion`; the header itself is generated from the
  spec as `Var3gppSbiClientCredentials`.

`uint64-fields.json` lists every property of the TS 32.291 specs that refers to
`Uint64`. Regenerate it when moving to another release:

```bash
hack/oss-overlay/gen-uint64-fields.py <internal-openapi>/spec/R19 > hack/oss-overlay/uint64-fields.json
```
