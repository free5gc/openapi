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
(metrics, redirect policy, golang-jwt integration, an error-status helper) and
the 3GPP fixes the generator cannot produce yet. Those are temporary
exceptions, recorded in the internal repository's
`docs/known-generator-bugs.md`; drop them from the overlay once the generator
is fixed. Each overlay step fails when it no longer finds its target, so a
fixed generator shows up as an error, not as a silently doubled change.

3GPP fixes that the spec *can* express are not here: they are JSON patches in
the internal repository's `spec/patches/R19/`, so the generator produces them.
These include the CHF 201 `Location` header (TS 32.291), `anN2ApId` as
`*int64`, `anType` as a value with `omitempty`, and the `OdbPacketServices`,
`AdditionalQosFlowInfo` and LMF broadcast enumerations.

| Change | Where | Why | Kind |
|--------|-------|-----|------|
| `MetricsHook` field, `Metrics()` / `SetMetrics()` | every `configuration.go` | `openapi.Configuration` requires `Metrics()` for outbound SBI metrics | non-3GPP |
| `redirectPolicy`, `RedirectPolicy()` / `SetRedirectPolicy()` | `upf/EvtExpos/configuration.go` | opt-in redirect rejection (`openapi.RedirectPolicyProvider`) | non-3GPP |
| `iss`, `sub`, `aud`, `exp`, `iat` replaced by embedded `jwt.RegisteredClaims` | `Nrf_AccTok_AccessTokenClaims` | the `oauth` package signs and parses the claims with golang-jwt | non-3GPP |
| An error response whose body cannot be decoded keeps its HTTP status: `openapi.UndecodableErrorBody` instead of `return nil, err` | error cases of every `api_*.go` | TS 29.500 clause 5.2.7.2 NOTE 5 allows a 404 without ProblemDetails, and a 307/308 often has no body; the client returned the decoding error and lost the status | 3GPP, temporary |
| `PartialSuccessReports` field | `CreateSMPolicySmPolicyUpdateNotificationResponse200` | the 200 response is a UeCampingRep or an array of PartialSuccessReport | 3GPP, temporary |
| `int32` → `uint64` for the fields in `uint64-fields.json` | charging models | TS 29.571 `Uint64`; the generator maps an integer without format to `int32` | 3GPP, temporary |
| integer types from `int-width-fields.json` (`uint32`, `uint64`, `int64`, `*int64`) | the models in the list | TS 29.571 `Uint32`/`Uint64` (also `ChargingId`, `RatingGroup`, `ServiceId`, `ReferenceId`) and the NGAP UE IDs of TS 38.413 do not fit in `int32` | 3GPP, temporary |
| `RequestBody` of the eeNotification callback is `Upf_EvtExpos_ExtNotificationData` | `upf/EvtExpos/api_subscriptions_collection.go` | TS 29.564 ExtNotificationData is one NotificationData or 2..N of them; the generator sends a single one as an array | 3GPP, temporary |
| `SharedTraceDataId` field | `Udr_DR_TraceDataOrSharedTraceDataId` | the SharedDataId string branch of the oneOf | 3GPP, temporary |
| ConditionItem fields merged in | `Nrf_NFMgmt_SelectionConditions` | oneOf ConditionItem / ConditionGroup; the generator kept only `and`/`or` | 3GPP, temporary |
| empty structs replaced: a string type, or a `Raw` field | `Pcf_UEPolCtrl_UePolicyTransferFailureCause`, `Udm_SDM_IpIndex`, the steering containers, `Udm_UEAU_HssAuthenticationVectors`, `EnhancedDiagnostics5G` | the generator emits these oneOf/anyOf as `struct{}`, which fails to decode any value | 3GPP, temporary |
| `decode.OneOf` / `encode.OneOf` replaced | `ModifySubscriptionRequestBody`, `ModifyAMFSetLevelBulkSubscriptionRequestBody`, `Udm_SDM_SmSubsData` | the Rel-19 AMF patch items are identical, so the first branch always wins; SmSubsData's fields are one branch, not two | 3GPP, temporary |

Hand-written files that live inside generated directories (listed in
`keep.txt`):

- `models/model_ausf_ueau_ue_authentication_ctx_links.go` (3GPP, temporary):
  accepts a single Link as well as an array of Links in `_links`.
- `models/model_links_value_schema.go` (3GPP, temporary): the same for the
  other bodies with `_links`.
- `models/model_create_sm_policy_sm_policy_update_notification_response200_partial.go`
  (3GPP, temporary): JSON encoding and validation for `PartialSuccessReports`.
- `models/model_upf_evt_expos_ext_notification_data.go` (3GPP, temporary):
  `Upf_EvtExpos_ExtNotificationData`, one notification as an object.
- `models/model_udr_dr_trace_data_or_shared_trace_data_id_oneof.go` (3GPP,
  temporary): JSON encoding of both branches of TraceDataOrSharedTraceDataId.
- `models/model_oneof_raw_json.go` (3GPP, temporary): keeps the raw JSON of the
  oneOf/anyOf types that are not enumerations.
- `models/model_oneof_methods.go` (3GPP, temporary): branch selection for the
  AMF event subscription patch bodies and for SmSubsData.
- `models/model_compat_rel17_names.go` (non-3GPP): deprecated aliases for the
  Rel-17 names that the Rel-19 generation renamed without changing their value
  (for example `Nrf_NFMgmt_NotificationEventType_REGISTERED`). Drop it in the
  next major release.
- `nrf/AccTok/api_access_token_request_cca.go` (non-3GPP): keeps
  `SetClientCredentialsAssertion`; the header itself is generated from the
  spec as `Var3gppSbiClientCredentials`.

`uint64-fields.json` lists every property of the TS 32.291 specs that refers to
`Uint64`. Regenerate it when moving to another release:

```bash
hack/oss-overlay/gen-uint64-fields.py <internal-openapi>/spec/R19 > hack/oss-overlay/uint64-fields.json
```

`int-width-fields.json` lists the properties whose 3GPP integer range does not
fit the `int32` the generator emits, other than those already in
`uint64-fields.json`: `Uint32`-based ones become `uint32`, `Uint64`-based ones
`uint64`, and the NGAP UE IDs `int64` (`*int64` when 0 must be sent). It was
produced by an audit of the Rel-19 yaml against the generated models; redo the
audit when moving to another release. `ratingGroup`, `chargingId`,
`volumeLimit` and `invocationSequenceNumber` are left out on purpose: widening
them breaks CHF, PCF and SMF, so they change together with those NFs.

## Changing generated code

`apply.sh` replaces every generated file, so a fix committed directly to a
generated file is lost at the next regeneration (the CHF `Location` was lost
twice this way). A change to generated code therefore goes, in this order of
preference, into the internal spec patches, an `overlay.py` step that fails
when it cannot find its target, or a hand-written file listed in `keep.txt`;
and it comes with a `*_test.go` next to the generated code that fails without
it (`apply.sh` keeps every `*_test.go`).
