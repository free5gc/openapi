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


def main():
    root = os.path.abspath(sys.argv[1])
    here = os.path.dirname(os.path.abspath(__file__))
    n = metrics_hooks(root)
    redirect_policy(root)
    index = model_index(root)
    access_token_claims(index)
    partial_success_reports(index)
    u = uint64_fields(index, os.path.join(here, "uint64-fields.json"))
    print(f"overlay: metrics hooks in {n} configurations, {u} uint64 fields, redirect policy, "
          "access token claims, partial success reports")


if __name__ == "__main__":
    try:
        main()
    except OverlayError as e:
        sys.exit(f"overlay.py: {e}")
