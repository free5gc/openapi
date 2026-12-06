#!/usr/bin/env python3
"""Apply the OSS-only changes to freshly generated code.

The internal openapi generator does not produce these, so apply.sh runs this
script after copying the generated code in. Every edit checks that it found
what it expects and fails otherwise: if the generator output changes, fix the
overlay instead of shipping a half-applied tree.

Usage: overlay.py <repo root>
"""

import glob
import json
import os
import re
import sys

MODULE = "github.com/free5gc/openapi"


class OverlayError(Exception):
    pass


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


def write(path, text):
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)


def add_import(src, path, alias=""):
    spec = f'{alias} "{path}"' if alias else f'"{path}"'
    if f'"{path}"' in src:
        return src
    if "import (\n" in src:
        return src.replace("import (\n", f"import (\n\t{spec}\n", 1)
    m = re.search(r"^import \"[^\"]+\"\n", src, re.M)
    if m:
        return src[: m.start()] + f"import (\n\t{spec}\n\t{m.group(0)[7:]})\n" + src[m.end():]
    m = re.search(r"^package \w+\n", src, re.M)
    if not m:
        raise OverlayError("no package clause")
    return src[: m.end()] + f"\nimport {spec}\n" + src[m.end():]


def struct_span(src, name):
    m = re.search(rf"^type {re.escape(name)} struct \{{\n", src, re.M)
    if not m:
        raise OverlayError(f"struct {name} not found")
    end = src.index("\n}\n", m.end())
    return m.end(), end + 1  # body start, index of closing brace


def append_to_struct(src, name, lines):
    _, close = struct_span(src, name)
    return src[:close] + lines + src[close:]


def remove_fields(src, name, json_names):
    start, close = struct_span(src, name)
    body = src[start:close]
    for jn in json_names:
        # The field line, with the comment lines and blank line before it.
        pat = re.compile(rf'(?:\n?(?:\t//[^\n]*\n)*)\t\w+ [^\n]*`json:"{re.escape(jn)}[,"][^\n]*\n')
        body, n = pat.subn("", body, count=1)
        if n != 1:
            raise OverlayError(f"{name}: field with json name {jn} not found")
    return src[:start] + body.lstrip("\n") + src[close:]


def model_index(root):
    index = {}
    for path in glob.glob(os.path.join(root, "models", "*.go")):
        for m in re.finditer(r"^type (\w+) struct \{", read(path), re.M):
            index[m.group(1)] = path
    return index


def metrics_hooks(root):
    """Outbound SBI metrics: openapi.Configuration requires Metrics()."""
    paths = sorted(glob.glob(os.path.join(root, "*", "*", "configuration.go")))
    paths = [p for p in paths if "/hack/" not in p]
    if not paths:
        raise OverlayError("no generated configuration.go found")
    for path in paths:
        src = read(path)
        if "MetricsHook" in src:
            continue
        src = add_import(src, MODULE)
        src, n = re.subn(r"(\thttpClient\s+\*http\.Client\n)", r"\1\tMetricsHook openapi.RequestMetricsHook\n", src, count=1)
        if n != 1:
            raise OverlayError(f"{path}: httpClient field not found")
        src += (
            "\nfunc (c *Configuration) Metrics() openapi.RequestMetricsHook {\n\treturn c.MetricsHook\n}\n"
            "\nfunc (c *Configuration) SetMetrics(h openapi.RequestMetricsHook) {\n\tc.MetricsHook = h\n}\n"
        )
        write(path, src)
    return len(paths)


def redirect_policy(root):
    """Opt-in redirect rejection policy (openapi.RedirectPolicyProvider) for UPF EE."""
    path = os.path.join(root, "upf", "EvtExpos", "configuration.go")
    src = read(path)
    if "redirectPolicy" in src:
        return
    src = append_to_struct(src, "Configuration", "\tredirectPolicy openapi.RedirectPolicy\n")
    src += (
        "\nfunc (c *Configuration) RedirectPolicy() openapi.RedirectPolicy {\n\treturn c.redirectPolicy\n}\n"
        "\nfunc (c *Configuration) SetRedirectPolicy(policy openapi.RedirectPolicy) {\n\tc.redirectPolicy = policy\n}\n"
    )
    write(path, src)


def access_token_claims(index):
    """The oauth package signs and parses the claims with golang-jwt: the
    registered JWT claims come from jwt.RegisteredClaims instead of plain fields."""
    name = "Nrf_AccTok_AccessTokenClaims"
    path = index[name]
    src = read(path)
    if "jwt.RegisteredClaims" in src:
        return
    src = remove_fields(src, name, ["iss", "sub", "aud", "exp", "iat"])
    src = append_to_struct(
        src, name,
        "\n\t// RegisteredClaims owns the standard iss, sub, aud, iat and exp JWT fields.\n\tjwt.RegisteredClaims\n",
    )
    src = add_import(src, "github.com/golang-jwt/jwt/v5")
    write(path, src)


def partial_success_reports(index):
    """See model_create_sm_policy_sm_policy_update_notification_response200_partial.go."""
    name = "CreateSMPolicySmPolicyUpdateNotificationResponse200"
    path = index[name]
    src = read(path)
    if "PartialSuccessReports" in src:
        return
    src = append_to_struct(
        src, name,
        "\n\t// The reports of the policy decisions only partially enforced, when the response is an array\n"
        "\t// of PartialSuccessReport. The other fields are then empty.\n"
        '\tPartialSuccessReports []Pcf_SMPolCtrl_PartialSuccessReport `json:"-" yaml:"-" bson:"-"`\n',
    )
    write(path, src)


def uint64_fields(index, list_path):
    """Charging volumes are Uint64 in TS 29.571; the generator maps an integer
    without format to int32."""
    count = 0
    for item in json.load(open(list_path, encoding="utf-8")):
        name, jn = item["struct"], item["json"]
        path = index.get(name)
        if path is None:
            raise OverlayError(f"struct {name} not found")
        src = read(path)
        start, close = struct_span(src, name)
        body = src[start:close]
        pat = re.compile(rf'^(\t\w+ )\*?(?:int32|int64|uint64)( `json:"{re.escape(jn)}[,"])', re.M)
        body, n = pat.subn(r"\1uint64\2", body, count=1)
        if n != 1:
            raise OverlayError(f"{name}.{jn}: integer field not found")
        write(path, src[:start] + body + src[close:])
        count += 1
    return count


# The error case of a generated client operation, when decoding the body fails: the decoding error
# is returned instead of the GenericOpenAPIError that carries the HTTP status.
ERROR_DECODE = re.compile(
    r"(\t\terr = openapi\.Deserialize\(\n\t\t\t(&?v\.\w+),\n(?:\t\t\t[^\n]*\n)*?\t\t\)\n)"
    r"\t\tif err != nil \{\n\t\t\treturn nil, err\n\t\t\}\n"
)
ERROR_DECODE_KEPT = (
    "\\1\t\tif err != nil {\n"
    "\t\t\topenapi.UndecodableErrorBody(\\2, localVarHTTPResponse.StatusCode)\n"
    "\t\t}\n"
)
ERROR_DECODE_LEFT = re.compile(
    r"openapi\.Deserialize\(\n\t\t\t&?v\.[^\n]*\n(?:\t\t\t[^\n]*\n)*?\t\t\)\n\t\tif err != nil \{\n\t\t\treturn nil, err\n"
)


def keep_error_status(root):
    """An error response whose body is not the error data structure of the operation, e.g. a 404
    without ProblemDetails (TS 29.500 clause 5.2.7.2, NOTE 5), keeps its HTTP status: the client
    returns the GenericOpenAPIError instead of the decoding error (see openapi.UndecodableErrorBody)."""
    paths = sorted(p for p in glob.glob(os.path.join(root, "*", "*", "api_*.go"))
                   if "/hack/" not in p and not p.endswith("_test.go"))
    count = applied = 0
    for path in paths:
        src = read(path)
        src, n = ERROR_DECODE.subn(ERROR_DECODE_KEPT, src)
        if ERROR_DECODE_LEFT.search(src):
            raise OverlayError(f"{path}: error response decoding in an unexpected form")
        if n:
            write(path, src)
            count += n
        if "openapi.UndecodableErrorBody(" in src:
            applied += 1
    if not applied:
        raise OverlayError("no error response decoding found in the generated clients")
    return count


def int_width_fields(index, list_path):
    """Integer types the generator gets wrong: it maps an integer without format to int32, but
    TS 29.571 Uint32 / Uint64 (and the types built on them, such as ChargingId, RatingGroup,
    ServiceId and ReferenceId) and the NGAP identifiers of TS 38.413 do not fit in int32.
    Each entry names the struct, the JSON name and the Go type to use."""
    count = 0
    for item in json.load(open(list_path, encoding="utf-8")):
        name, jn, typ = item["struct"], item["json"], item["type"]
        path = index.get(name)
        if path is None:
            raise OverlayError(f"struct {name} not found")
        src = read(path)
        start, close = struct_span(src, name)
        body = src[start:close]
        pat = re.compile(rf'^(\t\w+ )(\[\])?\*?(?:int32|int64|uint32|uint64)( `json:"{re.escape(jn)}[,"])', re.M)
        body, n = pat.subn(lambda m: m.group(1) + (m.group(2) or "") + typ + m.group(3), body, count=1)
        if n != 1:
            raise OverlayError(f"{name}.{jn}: integer field not found")
        write(path, src[:start] + body + src[close:])
        count += 1
    return count


def ext_notification_data(root):
    """TS 29.564 ExtNotificationData is one NotificationData, or an array of 2..N of them
    (bulk reporting). The generator collapses it to []NotificationData, so a single
    notification goes out as an array. The hand-written Upf_EvtExpos_ExtNotificationData
    (model_upf_evt_expos_ext_notification_data.go) sends one as an object."""
    path = os.path.join(root, "upf", "EvtExpos", "api_subscriptions_collection.go")
    src = read(path)
    if "models.Upf_EvtExpos_ExtNotificationData" in src:
        return
    old = "RequestBody []models.Upf_EvtExpos_NotificationData"
    if src.count(old) != 2:
        raise OverlayError(f"{path}: expected 2 eeNotification request bodies, found {src.count(old)}")
    write(path, src.replace(old, "RequestBody models.Upf_EvtExpos_ExtNotificationData"))


def trace_data_or_shared_id(index):
    """TS 29.505 TraceDataOrSharedTraceDataId is a TraceData object or a SharedDataId string.
    The generator keeps only the object; the field holds the string branch. See
    model_udr_dr_trace_data_or_shared_trace_data_id_oneof.go."""
    name = "Udr_DR_TraceDataOrSharedTraceDataId"
    path = index[name]
    src = read(path)
    if "SharedTraceDataId string" in src:
        return
    src = append_to_struct(
        src, name,
        "\n\t// SharedTraceDataId holds the SharedDataId string branch of the oneOf. When it is set, the\n"
        "\t// value is encoded as that string and the TraceData fields are ignored.\n"
        '\tSharedTraceDataId string `json:"-" yaml:"-" bson:"-"`\n',
    )
    write(path, src)


def selection_conditions_item(index):
    """TS 29.510 SelectionConditions is a ConditionItem or a ConditionGroup. The generator keeps
    only the ConditionGroup properties (and, or), so a ConditionItem is decoded as an empty
    object. The two property sets are disjoint: merging them keeps both branches."""
    name, item = "Nrf_NFMgmt_SelectionConditions", "Nrf_NFMgmt_ConditionItem"
    path = index[name]
    src = read(path)
    if "ConsumerNfTypes" in src:
        return
    isrc = read(index[item])
    istart, iclose = struct_span(isrc, item)
    src = append_to_struct(src, name, "\n" + isrc[istart:iclose])
    write(path, src)


# oneOf/anyOf schemas the generator emits as an empty struct: any value makes the whole body
# fail to decode. The enumerations among them (OdbPacketServices, AdditionalQosFlowInfo, the
# LMF broadcast ones) are fixed in the internal spec patches; the other unions keep the raw
# JSON (see model_oneof_raw_json.go).
EMPTY_STRUCT_ENUMS = {
    # string or N1N2MessTransferErrorReply: only the string branch is kept.
    "Pcf_UEPolCtrl_UePolicyTransferFailureCause": [],
}
EMPTY_STRUCT_RAW = [
    "Udm_SDM_IpIndex",
    "Udm_SDM_SteeringContainer",
    "Ausf_SoRProt_SteeringContainer",
    "Udm_UEAU_HssAuthenticationVectors",
    "Chf_ConvCharging_EnhancedDiagnostics5G",
    "Chf_OfflineOnlyCharging_EnhancedDiagnostics5G",
]


def empty_struct_types(root):
    count = 0
    for name in list(EMPTY_STRUCT_ENUMS) + EMPTY_STRUCT_RAW:
        hits = [p for p in glob.glob(os.path.join(root, "models", "*.go"))
                if re.search(rf"^type {re.escape(name)} (struct\{{\}}|string$|struct \{{\n\t// Raw )", read(p), re.M)]
        if len(hits) != 1:
            raise OverlayError(f"type {name}: expected one definition, found {len(hits)}")
        path = hits[0]
        src = read(path)
        if f"type {name} struct{{}}" not in src:
            continue  # already applied
        if name in EMPTY_STRUCT_ENUMS:
            repl = f"type {name} string\n"
            values = EMPTY_STRUCT_ENUMS[name]
            if values:
                width = max(len(f"{name}_{v}") for v in values)
                repl += f"\n// List of {name}\nconst (\n"
                for v in values:
                    repl += f'\t{(name + "_" + v).ljust(width)} {name} = "{v}"\n'
                repl += ")\n"
            src = src.replace(f"type {name} struct{{}}\n", repl, 1)
        else:
            src = src.replace(
                f"type {name} struct{{}}\n",
                f"type {name} struct {{\n"
                "\t// Raw holds the JSON value as received; see model_oneof_raw_json.go.\n"
                '\tRaw json.RawMessage `json:"-" yaml:"-" bson:"-"`\n'
                "}\n", 1)
            src = add_import(src, "encoding/json")
        write(path, src)
        count += 1
    return count


# Generated oneOf types whose decode.OneOf / encode.OneOf methods pick the wrong branch; the
# replacements are in model_oneof_methods.go.
ONEOF_METHODS = {
    # The two Rel-19 patch items have the same members: decode.OneOf always takes the first.
    "ModifySubscriptionRequestBody": (
        "unmarshalAmfUpdateBody(data, &o.AmfUpdateEventSubscriptions, &o.AmfUpdateEventOptions)", None),
    "ModifyAMFSetLevelBulkSubscriptionRequestBody": (
        "unmarshalAmfUpdateBody(data, &o.AmfUpdateEventSubscriptions, &o.AmfUpdateEventOptions)", None),
    # The fields are the properties of the ExtendedSmSubsData branch, not two branches.
    "Udm_SDM_SmSubsData": ("unmarshalSmSubsData(data, o)", "marshalSmSubsData(o)"),
}


def drop_unused_import(src, path):
    """Remove an import of path when the file no longer uses its package."""
    pkg = path.rsplit("/", 1)[-1]
    if re.search(rf"\b{re.escape(pkg)}\.", src.split(")\n", 1)[-1]):
        return src
    src = re.sub(rf'^\t"{re.escape(path)}"\n', "", src, count=1, flags=re.M)
    return src.replace("import (\n)\n\n", "").replace("import (\n)\n", "")


def oneof_methods(index):
    for name, (dec, enc) in ONEOF_METHODS.items():
        path = index[name]
        src = read(path)
        if dec in src:
            continue
        for old, new in (("return decode.OneOf(data, o)", dec), ("return encode.OneOf(&o)", enc)):
            if new is None:
                continue
            if src.count(old) != 1:
                raise OverlayError(f"{name}: expected one '{old}'")
            src = src.replace(old, "return " + new)
        src = drop_unused_import(src, f"{MODULE}/decode")
        src = drop_unused_import(src, f"{MODULE}/encode")
        write(path, src)


def main():
    root = os.path.abspath(sys.argv[1])
    here = os.path.dirname(os.path.abspath(__file__))
    n = metrics_hooks(root)
    redirect_policy(root)
    index = model_index(root)
    access_token_claims(index)
    partial_success_reports(index)
    u = uint64_fields(index, os.path.join(here, "uint64-fields.json"))
    w = int_width_fields(index, os.path.join(here, "int-width-fields.json"))
    ext_notification_data(root)
    trace_data_or_shared_id(index)
    selection_conditions_item(index)
    s = empty_struct_types(root)
    oneof_methods(index)
    e = keep_error_status(root)
    print(f"overlay: metrics hooks in {n} configurations, {u} uint64 fields, {w} integer widths, "
          f"{s} empty structs, {e} error statuses kept, redirect policy, access token claims, "
          "partial success reports, eeNotification body, trace data oneOf, selection conditions, "
          "oneOf methods")

if __name__ == "__main__":
    try:
        main()
    except OverlayError as e:
        sys.exit(f"overlay.py: {e}")
