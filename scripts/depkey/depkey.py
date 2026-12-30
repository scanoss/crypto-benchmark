#!/usr/bin/env python3
"""Answer key of suite E's real-dependencies track for one Python program
(METHODOLOGY.md, "Suite E real dependencies"). It parses the sources with
Python's own ast module, runs nothing of them, and uses no tool under test.

  depkey.py --app DIR --deps DIR --entry MODULE[:FUNCTION] [--out FILE]

--deps holds one directory per distribution, <name>@<version>, with the files
it installs. Labels:

  reachable     a chain of calls that names resolve exactly leads to the site
                from the entry point or from the body of a module it imports
  unreachable   not reached even when a name is taken to call every function
                of that name in every module the program can import
  undetermined  all the others

A file calls.tsv beside FILE gets the module, version, file, first and last
line of every call into a cryptographic API.
"""
import argparse
import ast
import collections
import json
import os
import re
import sys
import warnings

warnings.filterwarnings("ignore", category=SyntaxWarning)
sys.setrecursionlimit(10000)

# Cryptographic libraries: a call into one is a site, their own code is not.
CRYPTO_DISTS = {"cryptography", "pycryptodome", "pycryptodomex", "pycrypto", "pynacl", "rsa", "ecdsa", "pyopenssl",
                "curve25519-donna", "ed25519", "coincurve", "secp256k1", "starkbank-ecdsa", "tinyec", "m2crypto"}

PREFIXES = [  # dotted callee prefix, algorithm
    ("hashlib.md5", "MD5"), ("hashlib.sha1", "SHA-1"), ("_md5.md5", "MD5"), ("_sha1.sha1", "SHA-1"),
    ("cryptography.hazmat.primitives.hashes.MD5", "MD5"), ("cryptography.hazmat.primitives.hashes.SHA1", "SHA-1"),
    ("cryptography.hazmat.primitives.asymmetric.rsa.", "RSA"), ("cryptography.hazmat.primitives.asymmetric.dsa.", "DSA"),
    ("cryptography.hazmat.primitives.asymmetric.ec.", "EC"),
    ("cryptography.hazmat.primitives.asymmetric.ed25519.", "Ed25519"),
    ("cryptography.hazmat.primitives.asymmetric.x25519.", "X25519"),
    ("Crypto.Hash.MD5.", "MD5"), ("Crypto.Hash.SHA1.", "SHA-1"), ("Crypto.Hash.SHA.", "SHA-1"),
    ("Crypto.PublicKey.RSA.", "RSA"), ("Crypto.PublicKey.DSA.", "DSA"), ("Crypto.PublicKey.ECC.", "EC"),
    ("rsa.", "RSA"), ("ecdsa.", "ECDSA"), ("nacl.signing.", "Ed25519"), ("nacl.public.", "X25519"),
]

# Decorators that hand the function to nobody.
PLAIN_DECORATORS = {"staticmethod", "classmethod", "property", "cached_property", "abstractmethod", "overload", "wraps",
                    "lru_cache", "cache", "contextmanager", "asynccontextmanager", "setter", "getter", "deleter",
                    "final", "override", "deprecated", "singledispatch", "total_ordering", "dataclass", "no_type_check"}

CRYPTO_API = re.compile(r"^(hashlib|hmac|ssl|secrets|_md5|_sha1|cryptography|Crypto|Cryptodome|OpenSSL|nacl|rsa|ecdsa|jwt|jose|paramiko)(\.|$)")
CRYPTO_IMPORT = re.compile(r"^(cryptography|Crypto|Cryptodome|OpenSSL|nacl|rsa|ecdsa)(\.|$)")
DYNAMIC_IMPORT = {"import_module", "__import__", "iter_modules", "walk_packages"}
CRYPTO_METHODS = {"sign", "verify", "encrypt", "decrypt", "exchange", "derive", "generate", "digest", "hexdigest", "update", "finalize", "public_key",
                  "private_bytes", "public_bytes", "private_numbers", "public_numbers", "sign_digest", "verify_digest", "export_key", "import_key"}
TEST_DIRS = {"test", "tests", "testing"}


def algorithm(callee, call):
    callee = callee.replace("Cryptodome.", "Crypto.", 1)
    for prefix, name in PREFIXES:
        if callee == prefix or (prefix.endswith(".") and callee.startswith(prefix)):
            return name
    if callee == "hashlib.new":
        args = call.args[:1] or [k.value for k in call.keywords if k.arg == "name"]
        if args and isinstance(args[0], ast.Constant) and isinstance(args[0].value, str):
            return {"md5": "MD5", "sha1": "SHA-1", "sha-1": "SHA-1"}.get(args[0].value.lower())
    return None


class Unit:
    """Code that runs together: a module's body with its class bodies, or one
    function with the functions defined in it."""

    def __init__(self, module, qualname, node, cls=None):
        self.module, self.qualname, self.node, self.cls = module, qualname, node, cls
        self.names, self.strings = set(), set()
        self.imports = []      # (level, module, name or None, bound name, certain)
        self.calls = []        # (Call, certain)
        self.key = f"{module.name}:{qualname}"


class Module:
    def __init__(self, name, path, owner, rel, is_pkg):
        self.name, self.path, self.owner, self.rel, self.is_pkg = name, path, owner, rel, is_pkg
        self.units, self.functions, self.classes = [], {}, {}
        self.scope = {}        # top-level name to what an import binds: (module, attribute or None)
        self.exports = []

    def absolute(self, level, mod):
        if not level:
            return mod or ""
        parts = self.name.split(".")
        parts = parts[:len(parts) - level + (1 if self.is_pkg else 0)]
        return ".".join(parts + ([mod] if mod else []))


class Class:
    def __init__(self, module, node):
        self.module, self.node, self.methods = module, node, {}


def type_checking(test):
    return (isinstance(test, ast.Name) and test.id == "TYPE_CHECKING") or (isinstance(test, ast.Attribute) and test.attr == "TYPE_CHECKING")


def read_module(m):
    with open(m.path, "rb") as f:
        tree = ast.parse(f.read())
    body = Unit(m, "<module>", tree)
    m.units.append(body)

    def visit(node, unit, prefix, cls, top, certain):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef)):
            for d in node.decorator_list + node.args.defaults + [x for x in node.args.kw_defaults if x]:
                visit(d, unit, prefix, cls, False, certain)
            if unit.node is not tree:  # nested: part of the function that defines it
                for c in node.body:
                    visit(c, unit, prefix, cls, False, False)
                return
            u = Unit(m, prefix + node.name, node, cls)
            u.decorators = {n for d in node.decorator_list for n in [last_name(d)] if n}
            m.units.append(u)
            if cls:
                cls.methods[node.name] = u
            elif top:
                m.functions[node.name] = u
            for c in node.body:
                visit(c, u, prefix + node.name + ".", cls, False, True)
            return
        if isinstance(node, ast.ClassDef):
            c = cls
            if unit.node is tree:
                c = Class(m, node)
                if top:
                    m.classes[node.name] = c
            for d in node.decorator_list + node.bases + [k.value for k in node.keywords]:
                visit(d, unit, prefix, cls, False, certain)
            for x in node.body:
                visit(x, unit, prefix + node.name + ".", c, False, certain)
            return
        if isinstance(node, ast.If) and type_checking(node.test):
            for c in node.orelse:
                visit(c, unit, prefix, cls, top, certain)
            return
        if isinstance(node, (ast.Import, ast.ImportFrom)):
            for a in node.names:
                if isinstance(node, ast.Import):
                    bound, target = (a.asname, (a.name, None)) if a.asname else (a.name.split(".")[0],) * 2
                    if not a.asname:
                        target = (target, None)
                    unit.imports.append((a.name, None, certain))
                else:
                    base = m.absolute(node.level, node.module)
                    bound, target = a.asname or a.name, (base, a.name)
                    unit.imports.append((base, a.name, certain))
                    unit.names.add(a.name)
                if unit.node is tree and prefix == "":
                    m.scope.setdefault(bound, target)
                else:
                    unit.local = getattr(unit, "local", {})
                    unit.local.setdefault(bound, target)
            return
        if isinstance(node, ast.Call):
            unit.calls.append((node, certain))
        elif isinstance(node, ast.Name):
            unit.names.add(node.id)
        elif isinstance(node, ast.Attribute):
            unit.names.add(node.attr)
        elif isinstance(node, ast.Constant) and isinstance(node.value, str) and len(node.value) < 200:
            unit.strings.add(node.value)
        handlers = isinstance(node, ast.ExceptHandler)
        for c in ast.iter_child_nodes(node):
            visit(c, unit, prefix, cls, top and isinstance(node, (ast.Module, ast.If, ast.Try, ast.With)), certain and not handlers and not isinstance(node, ast.Lambda))

    for c in tree.body:
        visit(c, body, "", None, True, True)


def last_name(d):
    if isinstance(d, ast.Call):
        d = d.func
    return d.attr if isinstance(d, ast.Attribute) else d.id if isinstance(d, ast.Name) else None


def dotted(node):
    parts = []
    while isinstance(node, ast.Attribute):
        parts.append(node.attr)
        node = node.value
    if isinstance(node, ast.Name):
        return [node.id] + parts[::-1]
    return None


class Program:
    def __init__(self):
        self.modules, self.broken = {}, []
        self.entry_points = collections.defaultdict(list)  # group to module:attr

    def add_tree(self, root, owner, skip_tests=True):
        for base, dirs, files in os.walk(root):
            dirs[:] = sorted(d for d in dirs if d not in (".git", "__pycache__", "node_modules", ".venv", "venv") and not d.endswith((".dist-info", ".data")))
            for f in sorted(files):
                if not f.endswith(".py"):
                    continue
                rel = os.path.relpath(os.path.join(base, f), root)
                parts = rel[:-3].split(os.sep)
                if owner is None and parts[0] == "src" and len(parts) > 1:
                    parts = parts[1:]
                pkg = parts[-1] == "__init__"
                name = ".".join(parts[:-1] if pkg else parts)
                if not name or name in self.modules:
                    continue
                m = Module(name, os.path.join(base, f), owner, rel.replace(os.sep, "/"), pkg)
                try:
                    read_module(m)
                except (SyntaxError, ValueError, RecursionError) as e:
                    self.broken.append(f"{rel}: {e}")
                    continue
                self.modules[name] = m
        for base, dirs, _ in os.walk(root):
            for d in dirs:
                p = os.path.join(base, d, "entry_points.txt")
                if d.endswith(".dist-info") and os.path.exists(p):
                    group = None
                    for line in open(p, encoding="utf-8"):
                        line = line.strip()
                        if line.startswith("["):
                            group = line.strip("[]")
                        elif "=" in line and group not in ("console_scripts", "gui_scripts"):
                            self.entry_points[group].append(line.split("=", 1)[1].split("[")[0].strip())
            break

    # Exact resolution.
    def resolve(self, m, unit, parts, depth=0):
        """What a dotted name is: ("def", Unit), ("class", Class), ("module", name) or ("external", dotted)."""
        if depth > 12:
            return None
        head, rest = parts[0], parts[1:]
        target = getattr(unit, "local", {}).get(head) if unit else None
        if target is None:
            if head in m.functions:
                return ("def", m.functions[head]) if not rest else None
            if head in m.classes:
                return self.member(m.classes[head], rest)
            target = m.scope.get(head)
        if target is None:
            sub = f"{m.name}.{head}"
            if m.is_pkg and unit is None and sub in self.modules:
                return self.into(sub, rest, depth)
            return None
        mod, attr = target
        return self.into(mod, ([attr] if attr else []) + rest, depth)

    def into(self, mod, rest, depth):
        while rest and f"{mod}.{rest[0]}" in self.modules and not self.defines(mod, rest[0]):
            mod, rest = f"{mod}.{rest[0]}", rest[1:]
        if mod not in self.modules:
            return ("external", ".".join([mod] + rest))
        if not rest:
            return ("module", mod)
        return self.resolve(self.modules[mod], None, rest, depth + 1)

    def defines(self, mod, name):
        m = self.modules.get(mod)
        return m is not None and (name in m.functions or name in m.classes)

    def member(self, cls, rest):
        if not rest:
            return ("class", cls)
        if len(rest) == 1:
            u = self.method(cls, rest[0])
            return ("def", u) if u else None
        return None

    def method(self, cls, name, depth=0):
        if name in cls.methods:
            return cls.methods[name]
        for b in cls.node.bases:
            parts = dotted(b)
            r = self.resolve(cls.module, None, parts) if parts and depth < 12 else None
            if r and r[0] == "class":
                u = self.method(r[1], name, depth + 1)
                if u:
                    return u
            elif r is None or r[0] != "class":
                return None  # an unknown base may define it
        return None

    def target(self, unit, call):
        parts = dotted(call.func)
        if not parts:
            return None
        if parts[0] in ("self", "cls") and unit.cls and len(parts) == 2:
            u = self.method(unit.cls, parts[1])
            return ("def", u) if u else None
        return self.resolve(unit.module, unit, parts)

    def parents(self, name):
        parts = name.split(".")
        return [".".join(parts[:i]) for i in range(1, len(parts) + 1) if ".".join(parts[:i]) in self.modules]

    def imported(self, base, attr):
        out = self.parents(base)
        if attr and f"{base}.{attr}" in self.modules:
            out.append(f"{base}.{attr}")
        return out

    def exact(self, start):
        chain, queue = {}, collections.deque()

        def push(u, via):
            if u is not None and u.key not in chain:
                chain[u.key] = via + [u.key]
                queue.append(u)
        for u in start:
            push(u, [])
        while queue:
            u = queue.popleft()
            via = chain[u.key]
            for base, attr, certain in u.imports:
                if certain:
                    for name in self.imported(base, attr):
                        push(self.modules[name].units[0], via)
            for call, certain in u.calls:
                r = self.target(u, call) if certain else None
                if r and r[0] == "def":
                    push(r[1], via)
                elif r and r[0] == "class":
                    push(self.method(r[1], "__init__") or self.method(r[1], "__new__"), via)
        return chain

    def possible(self, start):
        by_name = collections.defaultdict(list)   # names to units, of the modules reached so far
        names, prefixes, chain, queue = set(), set(), {}, collections.deque()
        modules = set()

        def push(u, via):
            if u.key not in chain:
                chain[u.key] = via + [u.key]
                queue.append(u)

        def load(name, via):
            for n in self.parents(name):
                if n in modules:
                    continue
                modules.add(n)
                m = self.modules[n]
                push(m.units[0], via)
                body = chain[m.units[0].key]
                for u in m.units[1:]:
                    last = u.qualname.rsplit(".", 1)[-1]
                    external = u.cls is not None and u.cls.node.bases and any(self.external_base(u.cls))
                    handed = u.decorators - PLAIN_DECORATORS
                    if (last.startswith("__") and last.endswith("__")) or handed or last in names or external or any(last.startswith(p) for p in prefixes):
                        push(u, body)
                    else:
                        by_name[last].append(u)

        def mention(name, via):
            if name in names:
                return
            names.add(name)
            for u in by_name.pop(name, []):
                push(u, via)

        for u in start:
            load(u.module.name, [])
            push(u, [])
        def load_children(pkg, via):
            for n in children.get(pkg, []):
                load(n, via)

        children = collections.defaultdict(list)
        for n in self.modules:
            children[n.rpartition(".")[0]].append(n)
        while queue:
            u = queue.popleft()
            via = chain[u.key]
            pkg = u.module.name if u.module.is_pkg else u.module.name.rpartition(".")[0]
            if u.names & DYNAMIC_IMPORT:  # the name may be computed: any module beside this one
                load_children(pkg, via)
            for base, attr, _ in u.imports:
                for name in self.imported(base, attr):
                    load(name, via)
                if attr == "*" and base in self.modules:
                    for n in list(self.modules[base].functions):
                        mention(n, via)
            for n in u.names:
                mention(n, via)
            for s in u.strings:
                for group in (self.entry_points.get(s) or []):
                    mod, _, attr = group.partition(":")
                    load(mod, via)
                    for n in attr.split("."):
                        mention(n, via)
                if s.endswith("_") and s.isidentifier() and len(s) > 2 and s not in prefixes:
                    prefixes.add(s)
                    for n in [n for n in by_name if n.startswith(s)]:
                        mention(n, via)
                for part in re.split(r"[:,]", s) if len(s) < 120 else []:
                    dots = part.lstrip(".")
                    if not dots.replace(".", "").replace("_", "").isalnum():
                        continue
                    if part.endswith("."):  # "package." + name
                        load_children(dots.rstrip("."), via)
                        load_children(f"{pkg}.{dots}".rstrip("."), via)
                    for cand in {dots, f"{pkg}.{dots}"}:
                        bits = cand.split(".")
                        for i in range(len(bits), 0, -1):
                            if ".".join(bits[:i]) in self.modules:
                                if i == len(bits) or i > 1 or "." in part:
                                    load(".".join(bits[:i]), via)
                                break
                    for n in dots.split("."):
                        if n.isidentifier():
                            mention(n, via)
        return chain

    def external_base(self, cls):
        for b in cls.node.bases:
            parts = dotted(b)
            r = self.resolve(cls.module, None, parts) if parts else None
            if r and r[0] == "class":
                yield from self.external_base(r[1]) if r[1] is not cls else ()
            elif parts != ["object"]:
                yield True


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--app", required=True)
    ap.add_argument("--deps", required=True)
    ap.add_argument("--entry", required=True)
    ap.add_argument("--out")
    a = ap.parse_args()
    p = Program()
    mod, _, func = a.entry.partition(":")
    app_root = a.app
    p.add_tree(app_root, None)
    if mod not in p.modules:  # the package is in a subdirectory
        sys.exit(f"depkey: no module {mod} in {a.app}")
    for d in sorted(os.listdir(a.deps)):
        p.add_tree(os.path.join(a.deps, d), d)
    entry = p.modules[mod]
    start = [entry.units[0]]
    if func:
        r = p.resolve(entry, None, func.split("."))
        if not r or r[0] not in ("def", "class"):
            sys.exit(f"depkey: {a.entry} is not a function")
        start.append(r[1] if r[0] == "def" else r[1].methods.get("__call__") or r[1].methods.get("__init__"))
    start = [u for u in start if u]
    exact, possible = p.exact(start), p.possible(start)
    sites, calls = [], []
    for m in p.modules.values():
        if m.owner is None or m.owner.rpartition("@")[0].lower().replace("_", "-") in CRYPTO_DISTS:
            continue
        imports_crypto = any(CRYPTO_IMPORT.match(base) for u in m.units for base, _, _ in u.imports)
        for u in m.units:
            for call, _ in u.calls if not TEST_DIRS & set(m.rel.split("/")[:-1]) else []:
                r = p.target(u, call)
                name = r[1] if r and r[0] == "external" else None
                if r and r[0] in ("class", "def"):  # a crypto library that is one of the dependencies
                    owner = r[1].module
                    qual = r[1].node.name if r[0] == "class" else r[1].qualname
                    if owner.owner and owner.owner.rpartition("@")[0].lower().replace("_", "-") in CRYPTO_DISTS:
                        name = f"{owner.name}.{qual}"
                if CRYPTO_API.match(name or "") or (imports_crypto and r is None and last_name(call) in CRYPTO_METHODS):
                    calls.append(m.owner.rpartition("@")[::2] + (m.rel, call.lineno, call.end_lineno))
                alg = algorithm(name, call) if name else None
                if not alg:
                    continue
                dist, _, version = m.owner.rpartition("@")
                s = {"module": dist, "version": version, "file": m.rel, "lines": [call.lineno, call.end_lineno],
                     "function": f"{m.name}.{u.qualname}", "callee": name, "algorithm": alg}
                if u.key in exact:
                    s["label"], s["path"] = "reachable", exact[u.key]
                elif u.key in possible:
                    s["label"], s["path"] = "undetermined", possible[u.key]
                else:
                    s["label"] = "unreachable"
                sites.append(s)
    sites.sort(key=lambda s: (s["module"], s["file"], s["lines"][0], s["callee"]))
    n = collections.Counter(s["label"] for s in sites)
    print(f"reachable={n['reachable']} unreachable={n['unreachable']} undetermined={n['undetermined']} "
          f"modules={len({s['module'] for s in sites})} parsed={len(p.modules)} broken={len(p.broken)}")
    if a.out:
        with open(a.out, "w") as f:
            json.dump(sites, f, indent=2)
            f.write("\n")
        with open(os.path.join(os.path.dirname(os.path.abspath(a.out)), "calls.tsv"), "w") as f:
            f.writelines("\t".join(map(str, c)) + "\n" for c in sorted(set(calls)))


main()
