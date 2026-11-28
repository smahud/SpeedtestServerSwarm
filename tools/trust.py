#!/usr/bin/env python3
"""Operator trust toolset — dev/test trust domain (isolated, NOT production
root authority; per contract §7 the production root key stays offline with
the operator).

Subcommands:
  gen-root     <dir>          root + policy + release signing keys (test domain)
  manifest     <dir> <api>    build + sign a Master manifest for the network
  enroll       <dir> <api>    full enrollment flow (challenge + consent + join)
  verify       <dir> <file>   verify a Signed envelope against the root pub

All keys live under <dir>/trust/ — never committed; production uses the
operator's offline procedure (docs/architecture/trust.md).
"""
import base64
import json
import os
import sys
import time
import urllib.request

try:
    from nacl.signing import SigningKey, VerifyKey
except ImportError:
    os.system("pip install pynacl -q")
    from nacl.signing import SigningKey, VerifyKey

NETWORK_ID = "swarm-dev-0001"
CONSENT_VERSION = "tos-2026-11-27"


def canon(obj):
    return json.dumps(obj, sort_keys=True, separators=(",", ":")).encode()


def gen_root(d):
    os.makedirs(f"{d}/trust", exist_ok=True)
    keys = {}
    for name in ("root", "policy", "release", "node"):
        sk = SigningKey.generate()
        open(f"{d}/trust/{name}.key", "wb").write(bytes(sk))
        open(f"{d}/trust/{name}.pub", "wb").write(base64.b64encode(bytes(sk.verify_key)))
        keys[name] = base64.b64encode(bytes(sk.verify_key)).decode()
    # trust.json: public anchors only (this is what a node embeds)
    open(f"{d}/trust/trust.json", "w").write(json.dumps({
        "network_id": NETWORK_ID,
        "root": keys["root"],
        "policy": keys["policy"],
        "release": keys["release"],
    }, indent=2))
    print(f"root/policy/release/node keys + trust.json written to {d}/trust (DEV domain)")


def load_key(d, name):
    return SigningKey(bytes(open(f"{d}/trust/{name}.key", "rb").read()))


def manifest(d, api):
    root = load_key(d, "root")
    pol = load_key(d, "policy")
    policy = {
        "network_id": NETWORK_ID,
        "revision": int(time.time()),
        "valid_after": int(time.time()) - 60,
        "valid_until": int(time.time()) + 365 * 86400,
        "max_members": 1024,
        "allowed_roles": ["master", "node", "node+guest"],
        "update_channel": "",
    }
    pol_sig = pol.sign(canon(policy)).signature
    mf = {
        "network_id": NETWORK_ID,
        "revision": int(time.time()),
        "master_api": api,
        "discovery_url": api,
        "published_at": int(time.time()),
        "policy": policy,
        "policy_signature": base64.b64encode(pol_sig).decode(),
    }
    sig = root.sign(canon(mf)).signature
    env = {"payload": mf, "key_id": "root", "signature": base64.b64encode(sig).decode()}
    out = f"{d}/manifest.json"
    open(out, "w").write(json.dumps(env, indent=2))
    print("manifest signed:", out, "| master_api:", api)


def enroll(d, api):
    node = SigningKey.generate()
    node_id = base64.b64encode(bytes(node.verify_key)).decode()[:16]
    # identity proof: sign the nodeID with the node key (server semantics)
    ch_sig = node.sign(node_id.encode()).signature
    body = {
        "node_id": node_id,
        "pub_key": base64.b64encode(bytes(node.verify_key)).decode(),
        "endpoint": "https://node.example:8080",
        "role": "node",
        "consent_version": CONSENT_VERSION,
        "terms_accepted": True,
        "challenge": "unused-by-this-server",
        "challenge_sig": base64.b64encode(ch_sig).decode(),
    }
    req = urllib.request.Request(api.rstrip("/") + "/swarm/v1/enroll",
                                 data=json.dumps(body).encode(),
                                 headers={"content-type": "application/json"})
    try:
        resp = urllib.request.urlopen(req, timeout=15)
        print("enroll ->", resp.status, resp.read().decode()[:300])
    except urllib.error.HTTPError as e:
        print("enroll ->", e.code, e.read().decode()[:300])


def verify(d, path):
    env = json.load(open(path))
    trust = json.load(open(f"{d}/trust/trust.json"))
    vk = VerifyKey(base64.b64decode(trust[env.get("key_id", "root")]))
    vk.verify(canon(env["payload"]), base64.b64decode(env["signature"]))
    print("VERIFIED:", env["key_id"], "->", json.dumps(env["payload"])[:120])


if __name__ == "__main__":
    cmd = sys.argv[1] if len(sys.argv) > 1 else ""
    d = sys.argv[2] if len(sys.argv) > 2 else "trust-lab"
    if cmd == "gen-root":
        gen_root(d)
    elif cmd == "manifest":
        manifest(d, sys.argv[3] if len(sys.argv) > 3 else "https://master.example:8080")
    elif cmd == "enroll":
        enroll(d, sys.argv[3] if len(sys.argv) > 3 else "https://master.example:8080")
    elif cmd == "verify":
        verify(d, sys.argv[3])
    else:
        print(__doc__)
