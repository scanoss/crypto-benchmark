import java.io.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import java.util.jar.*;
import java.util.regex.*;
import java.util.stream.*;
import org.objectweb.asm.*;
import org.objectweb.asm.tree.*;
import org.objectweb.asm.tree.analysis.*;

/**
 * Answer key of suite E's real-dependencies track for one Java program (METHODOLOGY.md, "Suite E real
 * dependencies"). It reads bytecode with ASM, runs nothing of the program, and uses no tool under test.
 *
 *   java -cp asm*.jar DepKey.java MAIN_CLASS APP_CLASSES DEPS.tsv OUT.json
 *
 * APP_CLASSES is a colon-separated list of class directories and jars. A DEPS.tsv line is "group:artifact, version,
 * jar, sources directory", the last empty when the artifact publishes no sources. A file calls.tsv beside OUT.json gets
 * the module, version, file and line of every call into a cryptographic API. Labels:
 *
 *   reachable     a chain of calls with one possible target each leads to the site from main
 *   unreachable   not reached even when every method of the application runs, every class that a string, a resource
 *                 file, an annotation or a class literal names is created, and a call goes to every created subtype
 *   undetermined  all the others
 */
public class DepKey {
    record Dep(String module, String version, Path sources) {}
    static final class Method {
        final Type owner; final MethodNode node;
        Method(Type owner, MethodNode node) { this.owner = owner; this.node = node; }
        String key() { return owner.node.name + "." + node.name + node.desc; }
        String show() { return owner.node.name.replace('/', '.') + "." + node.name; }
        boolean is(int flag) { return (node.access & flag) != 0; }
    }
    static final class Type {
        final ClassNode node; final Dep dep;  // dep is null for the application
        final Map<String, Method> methods = new LinkedHashMap<>();
        final List<Type> subtypes = new ArrayList<>();
        Type(ClassNode node, Dep dep) {
            this.node = node; this.dep = dep;
            for (MethodNode m : node.methods) methods.put(m.name + m.desc, new Method(this, m));
        }
        boolean isAbstract() { return (node.access & (Opcodes.ACC_ABSTRACT | Opcodes.ACC_INTERFACE)) != 0; }
    }

    static final Map<String, Type> types = new HashMap<>();
    static final Set<String> resourceNames = new HashSet<>();
    static final Pattern CLASS_NAME = Pattern.compile("[A-Za-z_][\\w$]*(?:[./][A-Za-z_][\\w$]*)+");
    static final Pattern ALGORITHM = Pattern.compile("(?i)md5|sha-?1(?!\\d)|^sha$|rsa|dsa|ec(?![a-z])|ecdh|ecies|ed25519|ed448|x25519|x448|xdh");
    static final Pattern CRYPTO_CALL = Pattern.compile("^(java/security/|javax/crypto/|javax/net/ssl/|org/bouncycastle/|org/conscrypt/|com/google/crypto/tink/|org/apache/commons/codec/digest/)");
    static final Set<String> FACTORIES = Set.of("java/security/MessageDigest", "java/security/Signature", "java/security/KeyPairGenerator",
        "java/security/KeyFactory", "java/security/AlgorithmParameters", "javax/crypto/Cipher", "javax/crypto/KeyAgreement", "javax/crypto/Mac");
    // Cryptographic libraries: a provider's own code is not a use by the program.
    static final Pattern CRYPTO_LIBRARY = Pattern.compile("^(org\\.bouncycastle|org\\.conscrypt|com\\.google\\.crypto\\.tink|software\\.amazon\\.cryptools|net\\.i2p\\.crypto):.*");

    public static void main(String[] args) throws Exception {
        String main = args[0].replace('.', '/');
        for (String p : args[1].split(":")) load(Path.of(p), null);
        for (String line : Files.readAllLines(Path.of(args[2]))) {
            String[] f = line.split("\t", -1);
            load(Path.of(f[2]), new Dep(f[0], f[1], f[3].isEmpty() ? null : Path.of(f[3])));
        }
        for (Type t : types.values()) {
            for (String s : supers(t.node)) if (types.containsKey(s)) types.get(s).subtypes.add(t);
        }
        Type start = types.get(main);
        Method entry = start == null ? null : start.methods.get("main([Ljava/lang/String;)V");
        if (entry == null) entry = start == null ? null : start.methods.get("main()V");
        if (entry == null) throw new IllegalArgumentException("no main in " + args[0]);
        Map<String, List<String>> exact = exact(entry), possible = new Possible().run(entry);
        write(Path.of(args[3]), exact, possible);
    }

    static List<String> supers(ClassNode n) {
        List<String> out = new ArrayList<>(n.interfaces);
        if (n.superName != null) out.add(n.superName);
        return out;
    }

    static void load(Path p, Dep dep) throws IOException {
        if (Files.isDirectory(p)) {
            try (Stream<Path> files = Files.walk(p)) {
                for (Path f : (Iterable<Path>) files.filter(Files::isRegularFile)::iterator) add(p.relativize(f).toString(), Files.readAllBytes(f), dep);
            }
            return;
        }
        try (JarFile jar = new JarFile(p.toFile())) {
            for (JarEntry e : Collections.list(jar.entries())) {
                if (!e.isDirectory() && !e.getName().startsWith("META-INF/versions/")) add(e.getName(), jar.getInputStream(e).readAllBytes(), dep);
            }
        }
    }

    static void add(String name, byte[] data, Dep dep) {
        if (name.endsWith(".class")) {
            ClassNode n = new ClassNode();
            try { new ClassReader(data).accept(n, ClassReader.SKIP_FRAMES); } catch (RuntimeException e) { return; }
            if ((n.access & Opcodes.ACC_MODULE) == 0) types.putIfAbsent(n.name, new Type(n, dep));
        } else if (name.startsWith("META-INF/services/") || name.matches(".*\\.(factories|imports|xml|properties|ya?ml|json|handlers|schemas|conf)")) {
            if (data.length > 4_000_000) return;
            Matcher m = CLASS_NAME.matcher(name.substring(name.lastIndexOf('/') + 1) + "\n" + new String(data, StandardCharsets.UTF_8));
            while (m.find()) resourceNames.add(m.group().replace('.', '/'));
        }
    }

    /** The method a call on owner runs when the receiver is exactly owner, or null when it is outside the program. */
    static Method lookup(String owner, String sig) {
        Deque<String> todo = new ArrayDeque<>(List.of(owner));
        Method inherited = null;
        Set<String> seen = new HashSet<>();
        for (Type t = types.get(owner); t != null; t = types.get(t.node.superName == null ? "" : t.node.superName)) {
            Method m = t.methods.get(sig);
            if (m != null) return m;
        }
        while (!todo.isEmpty()) {
            Type t = types.get(todo.pop());
            if (t == null || !seen.add(t.node.name)) continue;
            Method m = t.methods.get(sig);
            if (m != null && (inherited == null || inherited.is(Opcodes.ACC_ABSTRACT))) inherited = m;
            todo.addAll(supers(t.node));
        }
        return inherited;
    }

    static Set<Type> withSubtypes(Type t) {
        Set<Type> out = new LinkedHashSet<>();
        Deque<Type> todo = new ArrayDeque<>(List.of(t));
        while (!todo.isEmpty()) { Type x = todo.pop(); if (out.add(x)) todo.addAll(x.subtypes); }
        return out;
    }

    // Calls with one possible target.
    static Map<String, List<String>> exact(Method entry) {
        Map<String, List<String>> chain = new HashMap<>();
        Deque<Method> queue = new ArrayDeque<>();
        java.util.function.BiConsumer<Method, List<String>> push = (m, via) -> {
            if (m == null || m.is(Opcodes.ACC_ABSTRACT) || chain.containsKey(m.key())) return;
            List<String> c = new ArrayList<>(via); c.add(m.show());
            chain.put(m.key(), c); queue.add(m);
        };
        push.accept(entry.owner.methods.get("<clinit>()V"), List.of());
        push.accept(entry, List.of());
        while (!queue.isEmpty()) {
            Method m = queue.poll();
            List<String> via = chain.get(m.key());
            for (AbstractInsnNode in : m.node.instructions) {
                String init = in instanceof FieldInsnNode f && (f.getOpcode() == Opcodes.GETSTATIC || f.getOpcode() == Opcodes.PUTSTATIC) ? f.owner
                    : in instanceof MethodInsnNode c && c.getOpcode() == Opcodes.INVOKESTATIC ? c.owner
                    : in instanceof TypeInsnNode t && t.getOpcode() == Opcodes.NEW ? t.desc : null;
                for (Type t = types.get(init == null ? "" : init); t != null; t = types.get(t.node.superName == null ? "" : t.node.superName))
                    push.accept(t.methods.get("<clinit>()V"), via);
                if (!(in instanceof MethodInsnNode c)) continue;
                Method target = lookup(c.owner, c.name + c.desc);
                if (c.getOpcode() == Opcodes.INVOKEVIRTUAL || c.getOpcode() == Opcodes.INVOKEINTERFACE) {
                    Type t = types.get(c.owner);
                    if (t == null) continue;
                    Set<Method> all = new HashSet<>();
                    for (Type s : withSubtypes(t)) if (!s.isAbstract()) all.add(lookup(s.node.name, c.name + c.desc));
                    target = all.size() == 1 ? all.iterator().next() : null;
                }
                push.accept(target, via);
            }
        }
        return chain;
    }

    /** What may run, erring on the side of too much. */
    static final class Possible {
        final Map<String, List<String>> chain = new HashMap<>();
        final Deque<Method> queue = new ArrayDeque<>();
        final Set<String> created = new HashSet<>();
        final Map<String, List<List<String>>> calls = new HashMap<>();  // "owner sig" to the chain of its first caller
        final Map<String, Map<String, List<String>>> wanted = new HashMap<>();  // type to signatures called on it

        void push(Method m, List<String> via) {
            if (m == null || chain.containsKey(m.key())) return;
            List<String> c = new ArrayList<>(via); c.add(m.show());
            chain.put(m.key(), c); queue.add(m);
        }

        void init(String name, List<String> via) {
            Type t = types.get(name);
            if (t != null) push(t.methods.get("<clinit>()V"), via);
        }

        /** A class whose objects exist: calls on any supertype may land in it, and so may calls from outside. */
        void create(String name, List<String> via, boolean byName) {
            Type t = types.get(name);
            if (t == null) return;
            if (byName) for (Method m : t.methods.values()) if (m.node.name.equals("<init>") || !m.is(Opcodes.ACC_PRIVATE)) push(m, via);
            if (!created.add(name)) return;
            init(name, via);
            boolean outside = false;
            Set<String> seen = new LinkedHashSet<>();
            Deque<String> todo = new ArrayDeque<>(List.of(name));
            while (!todo.isEmpty()) {
                String s = todo.pop();
                if (!seen.add(s)) continue;
                Type st = types.get(s);
                if (st == null) { outside |= !s.equals("java/lang/Object"); continue; }
                todo.addAll(supers(st.node));
            }
            for (String s : seen) for (var e : wanted.getOrDefault(s, Map.of()).entrySet()) push(lookup(name, e.getKey()), e.getValue());
            for (String s : seen) {
                Type st = types.get(s);
                if (st == null) continue;
                for (Method m : st.methods.values()) {
                    if (m.is(Opcodes.ACC_STATIC | Opcodes.ACC_PRIVATE) || m.node.name.startsWith("<")) continue;
                    // An override of a method of a class outside the program can be called from there; without that
                    // class's code, any non-private method of such a type is taken as one. An annotated method can
                    // be called by a framework.
                    if (outside && external(st, m) || m.node.visibleAnnotations != null
                        || m.node.name.matches("toString|hashCode|equals|compareTo|close|finalize|run|call|get|accept|apply"))
                        push(lookup(name, m.node.name + m.node.desc), via);
                }
            }
        }

        static final Map<String, Set<String>> JDK = new HashMap<>();

        /** Whether m overrides a method of a type outside the program (or one that cannot be inspected). */
        boolean external(Type t, Method m) {
            Deque<String> todo = new ArrayDeque<>(supers(t.node));
            Set<String> seen = new HashSet<>();
            while (!todo.isEmpty()) {
                String s = todo.pop();
                if (!seen.add(s)) continue;
                Type st = types.get(s);
                if (st != null) { todo.addAll(supers(st.node)); continue; }
                Set<String> names = JDK.computeIfAbsent(s, DepKey::outsideMethods);
                if (names == null || names.contains(m.node.name)) return true;
            }
            return false;
        }

        void call(String owner, String sig, List<String> via) {
            Type t = types.get(owner);
            if (t == null || wanted.computeIfAbsent(owner, k -> new HashMap<>()).putIfAbsent(sig, via) != null) return;
            for (Type s : withSubtypes(t)) if (created.contains(s.node.name)) push(lookup(s.node.name, sig), via);
            push(lookup(owner, sig), via);  // the declared method, or a default one
        }

        void annotation(List<AnnotationNode> nodes, List<String> via) {
            if (nodes != null) for (AnnotationNode a : nodes) value(a, via);
        }

        void value(Object v, List<String> via) {
            if (v instanceof AnnotationNode a) {
                Type t = types.get(org.objectweb.asm.Type.getType(a.desc).getInternalName());
                if (t != null && seenAnnotations.add(t.node.name)) { annotation(t.node.visibleAnnotations, via); }
                if (a.values != null) for (Object x : a.values) value(x, via);
            } else if (v instanceof List<?> l) for (Object x : l) value(x, via);
            else if (v instanceof org.objectweb.asm.Type t && t.getSort() == org.objectweb.asm.Type.OBJECT) create(t.getInternalName(), via, true);
            else if (v instanceof String s) named(s, via);
        }
        final Set<String> seenAnnotations = new HashSet<>();

        void named(String s, List<String> via) {
            if (s.length() > 300 || s.indexOf('.') < 0 && s.indexOf('/') < 0) return;
            Matcher m = CLASS_NAME.matcher(s);
            while (m.find()) create(m.group().replace('.', '/'), via, true);
        }

        Map<String, List<String>> run(Method entry) {
            push(entry, List.of());
            for (Type t : types.values()) if (t.dep == null) {
                List<String> via = List.of("(application) " + t.node.name.replace('/', '.'));
                create(t.node.name, via, true);
                for (Method m : t.methods.values()) push(m, via);
                annotation(t.node.visibleAnnotations, via);
            }
            for (String name : resourceNames) create(name, List.of("(named in a resource file)"), true);
            Set<String> annotated = new HashSet<>();
            while (!queue.isEmpty()) {
                Method m = queue.poll();
                List<String> via = chain.get(m.key());
                if (annotated.add(m.owner.node.name)) {
                    annotation(m.owner.node.visibleAnnotations, via);
                    for (FieldNode f : m.owner.node.fields) annotation(f.visibleAnnotations, via);
                }
                annotation(m.node.visibleAnnotations, via);
                for (AbstractInsnNode in : m.node.instructions) {
                    if (in instanceof TypeInsnNode t && t.getOpcode() == Opcodes.NEW) create(t.desc, via, false);
                    else if (in instanceof FieldInsnNode f) init(f.owner, via);
                    else if (in instanceof LdcInsnNode l) value(l.cst, via);
                    else if (in instanceof InvokeDynamicInsnNode d) for (Object a : d.bsmArgs) { if (a instanceof Handle h) handle(h, via); else value(a, via); }
                    else if (in instanceof MethodInsnNode c) {
                        if (c.getOpcode() == Opcodes.INVOKESTATIC) init(c.owner, via);
                        if (c.getOpcode() == Opcodes.INVOKESTATIC || c.getOpcode() == Opcodes.INVOKESPECIAL) push(lookup(c.owner, c.name + c.desc), via);
                        else call(c.owner, c.name + c.desc, via);
                    }
                }
            }
            return chain;
        }

        void handle(Handle h, List<String> via) {
            if (h.getTag() == Opcodes.H_NEWINVOKESPECIAL) create(h.getOwner(), via, false);
            init(h.getOwner(), via);
            if (h.getTag() == Opcodes.H_INVOKEVIRTUAL || h.getTag() == Opcodes.H_INVOKEINTERFACE) call(h.getOwner(), h.getName() + h.getDesc(), via);
            else push(lookup(h.getOwner(), h.getName() + h.getDesc()), via);
        }
    }

    /** Names of the methods a JDK type declares or inherits; null when the type is not in the JDK either. */
    static Set<String> outsideMethods(String name) {
        try {
            Class<?> c = Class.forName(name.replace('/', '.'), false, ClassLoader.getPlatformClassLoader());
            Set<String> out = new HashSet<>();
            for (Class<?> k = c; k != null; k = k.getSuperclass()) for (var m : k.getDeclaredMethods()) out.add(m.getName());
            for (var m : c.getMethods()) out.add(m.getName());
            return out;
        } catch (ClassNotFoundException | LinkageError e) {
            return null;
        }
    }

    static String constant(Method m, MethodInsnNode call, Frame<SourceValue>[] frames) {
        Frame<SourceValue> f = frames[m.node.instructions.indexOf(call)];
        if (f == null) return null;
        int args = org.objectweb.asm.Type.getArgumentTypes(call.desc).length;
        Set<AbstractInsnNode> from = f.getStack(f.getStackSize() - args).insns;
        if (from.size() != 1 || !(from.iterator().next() instanceof LdcInsnNode l) || !(l.cst instanceof String s)) return null;
        return s;
    }

    static int lineOf(AbstractInsnNode in) {
        for (AbstractInsnNode x = in; x != null; x = x.getPrevious()) if (x instanceof LineNumberNode l) return l.line;
        return 0;
    }

    static void write(Path out, Map<String, List<String>> exact, Map<String, List<String>> possible) throws Exception {
        record Site(Dep dep, String file, int from, int to, String fn, String callee, String algorithm, String label, List<String> path) {}
        List<Site> sites = new ArrayList<>();
        Set<String> calls = new TreeSet<>();
        int noSources = 0;
        for (Type t : types.values()) {
            if (t.dep == null || CRYPTO_LIBRARY.matcher(t.dep.module + ":").matches()) continue;
            for (Method m : t.methods.values()) {
                Frame<SourceValue>[] frames = null;
                for (AbstractInsnNode in : m.node.instructions) {
                    if (in instanceof MethodInsnNode c && CRYPTO_CALL.matcher(c.owner).find() && t.node.sourceFile != null) {
                        String dir = t.node.name.substring(0, t.node.name.lastIndexOf('/') + 1);
                        calls.add(String.join("\t", t.dep.module, t.dep.version, dir + t.node.sourceFile, "" + lineOf(in)));
                    }
                    if (!(in instanceof MethodInsnNode c) || !c.name.equals("getInstance") || !FACTORIES.contains(c.owner)) continue;
                    if (frames == null) frames = new Analyzer<>(new SourceInterpreter()).analyze(t.node.name, m.node);
                    String alg = constant(m, c, frames);
                    if (alg == null || !ALGORITHM.matcher(alg).find()) continue;
                    // The source line: where the call and its constant are really written.
                    int line = lineOf(in);
                    int slash = t.node.name.lastIndexOf('/');
                    String rel = (slash < 0 ? "" : t.node.name.substring(0, slash + 1)) + t.node.sourceFile;
                    Path src = t.dep.sources == null ? null : t.dep.sources.resolve(rel);
                    int to = 0;
                    if (src != null && Files.isRegularFile(src)) {
                        List<String> lines = Files.readString(src, StandardCharsets.ISO_8859_1).lines().toList();
                        for (int i = line; i <= Math.min(lines.size(), line + 3) && to == 0; i++) if (lines.get(i - 1).contains("getInstance")) to = i;
                    }
                    if (to == 0) { noSources++; continue; }
                    List<String> path = exact.get(m.key());
                    String label = path != null ? "reachable" : (path = possible.get(m.key())) != null ? "undetermined" : "unreachable";
                    sites.add(new Site(t.dep, rel, line, to, m.show(), c.owner.replace('/', '.') + ".getInstance", alg, label, path));
                }
            }
        }
        sites.sort(Comparator.comparing((Site s) -> s.dep.module).thenComparing(Site::file).thenComparing(Site::from).thenComparing(Site::algorithm));
        StringBuilder b = new StringBuilder("[");
        Set<String> once = new HashSet<>();
        Map<String, Integer> n = new TreeMap<>();
        Set<String> modules = new HashSet<>();
        for (Site s : sites) {
            if (!once.add(s.dep.module + s.file + s.from + s.algorithm + s.callee)) continue;  // a finally block is compiled twice
            n.merge(s.label, 1, Integer::sum); modules.add(s.dep.module);
            b.append(b.length() > 1 ? ",\n  {" : "\n  {");
            b.append("\"module\": ").append(q(s.dep.module)).append(", \"version\": ").append(q(s.dep.version)).append(", \"file\": ").append(q(s.file))
                .append(", \"lines\": [").append(s.from).append(", ").append(s.to).append("], \"function\": ").append(q(s.fn))
                .append(", \"callee\": ").append(q(s.callee)).append(", \"algorithm\": ").append(q(s.algorithm)).append(", \"label\": ").append(q(s.label));
            if (s.path != null) b.append(", \"path\": [").append(s.path.stream().map(DepKey::q).collect(Collectors.joining(", "))).append("]");
            b.append("}");
        }
        Files.writeString(out, b.append("\n]\n"));
        Files.write(out.resolveSibling("calls.tsv"), calls);
        System.out.printf("reachable=%d unreachable=%d undetermined=%d modules=%d classes=%d without_sources=%d%n",
            n.getOrDefault("reachable", 0), n.getOrDefault("unreachable", 0), n.getOrDefault("undetermined", 0), modules.size(), types.size(), noSources);
    }

    static String q(String s) { return "\"" + s.replace("\\", "\\\\").replace("\"", "\\\"") + "\""; }
}
