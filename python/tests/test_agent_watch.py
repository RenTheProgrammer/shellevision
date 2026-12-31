import importlib.machinery, importlib.util, json, sys, time, types, unittest, unicodedata, re, io, contextlib, os
from datetime import datetime, timezone
from unittest import mock
sys.dont_write_bytecode = True
os.environ["XDG_CONFIG_HOME"] = "/nonexistent"  # the user's own config file must not matter
PATH = os.environ.get("AW", os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "agent-watch"))
l = importlib.machinery.SourceFileLoader("aw", PATH)
s = importlib.util.spec_from_loader("aw", l); aw = importlib.util.module_from_spec(s); l.exec_module(aw)
if hasattr(aw, "SESSIONS"): aw.SESSIONS = "/nonexistent"  # nor which sessions run now

TOOLS = {
 "starting": None,
 "reading": ("Read", {"file_path": "/a/b/c/d/e.cs"}),
 "working": ("Skill", {"skill": "x"}),
 "writing code": ("Edit", {"file_path": "/a/b.cs"}),
 "writing tests": ("Edit", {"file_path": "/a/FooTests.cs"}),
 "running tests": ("Bash", {"command": "dotnet test", "description": "Run the complete test suite of the whole solution please"}),
 "checking": ("Bash", {"command": "npm run lint"}),
}
def agent(name, phase="reading", age=1, end=False, handback=False, todos=None, model="claude-opus-4-5-20251101"):
    a = aw.Agent(f"/x/agent-{name}.jsonl")
    a.meta = {"agentType": "backend-developer", "description": name, "model": model}
    now = time.time()
    iso = lambda t: datetime.fromtimestamp(t, timezone.utc).isoformat()
    a.consume({"type": "user", "timestamp": iso(now - age - 754), "message": {"content": "x\n## Goal\n" + "Do something quite long and useful " * 5}})
    msgs = []
    if todos: msgs.append(("TodoWrite", {"todos": todos}))
    if TOOLS[phase]: msgs.append(TOOLS[phase])
    if handback: msgs.append(("SubagentHandback", {}))
    for n, i in msgs:
        a.consume({"type": "assistant", "timestamp": iso(now - age), "message": {"content": [{"type": "tool_use", "name": n, "input": i}]}})
    if end: a.consume({"type": "assistant", "timestamp": iso(now - age), "message": {"stop_reason": "end_turn", "content": []}})
    a.last_ts = now - age
    return a
strip = lambda s: re.sub(r"\x1b\[[0-9;]*m", "", s)
TODOS = [{"content": "thing %d with a long description that goes on and on and on" % i, "status": st, "activeForm": "doing"} for i, st in
         enumerate(["completed"] * 11 + ["in_progress"] + ["pending"] * 6)]

class Classic(unittest.TestCase):
    """The look every agent had before looks were derived: classic species, first variation, never rare."""
    def setUp(self):
        for n, v in (("look", lambda *_: aw.Look()), ("rarity", lambda *_: None)):
            if hasattr(aw, n): p = mock.patch.object(aw, n, v); p.start(); self.addCleanup(p.stop)
LARGE = lambda **k: aw.Options(clawd_size='large', **k)
class Clawd(Classic):
    def test_size_and_chars(self):
        for ph in TOOLS:
            a = agent("n", ph); self.assertEqual(a.phase(), ph)
            for w in (30, 46, 80):
                for t in range(200):
                    ls = aw.clawd(a, w, t, (1, 2, 3), LARGE())
                    self.assertEqual(len(ls), 3)
                    for x in ls:
                        self.assertLessEqual(aw.vis_len(x), w, (ph, w, t))
                        self.assertNotIn("…", x)
                        for ch in strip(x): self.assertNotIn(unicodedata.east_asian_width(ch), "WF")
    def scene(self, ph, ticks=200, w=80):
        a = agent("n", ph); return [[strip(x) for x in aw.clawd(a, w, t, (1, 2, 3), LARGE())] for t in range(0, ticks, 3)]
    def test_walk_and_prop(self):
        f = self.scene("reading", 400)
        xs = [x[1].index("▝▜") for x in f]
        self.assertEqual(max(xs) - min(xs), 24)
        self.assertTrue(all(abs(p - q) == 1 for p, q in zip(xs, xs[1:])))
        for i in range(len(xs) - 1):
            eye = f[i][0]; right = eye.index("⌕") > re.search("[▐]", eye).start()
            self.assertEqual(right, xs[i + 1] > xs[i])
        for ph in ("starting", "working"):
            self.assertFalse(any("⌕" in "".join(x) for x in self.scene(ph)))
    def test_blink_and_feet(self):
        f = self.scene("working", 600)
        self.assertEqual(sum("▐█████▌" in x[0] for x in f), 10)
        self.assertNotEqual(f[0][2].strip(), f[1][2].strip())
    def test_typing(self):
        for ph, sn in (("writing code", "return sweep(dust)"), ("writing tests", "assert it_works()")):
            f = self.scene(ph, 300)
            got = [x[1].split("▛▘")[1].replace("▌", "").strip() for x in f]
            self.assertEqual(got[:len(sn) + 1], [sn[:i].strip() for i in range(len(sn) + 1)])
            self.assertEqual(got[len(sn):len(sn) + 9], [sn] * 8 + [""])
            self.assertTrue(any("▌" in x[1].split("▛▘")[1] for x in f))
    def test_checks_and_thought(self):
        f = self.scene("running tests")
        for r in range(3): self.assertTrue(any("✓" in x[r] for x in f))
        self.assertIn(aw.fg(*aw.GREEN), "".join(aw.clawd(agent("n", "running tests"), 46, 0, (1, 2, 3), LARGE())))
        f = self.scene("checking")
        self.assertEqual([x[0].split("▌")[1].strip() for x in f[:4]], ["·", "· ∘", "· ∘ ○", ""])

class Small(Classic):
    def test_size(self):
        for ph in TOOLS:
            a = agent("n", ph)
            for w in (30, 46, 80):
                for t in range(200):
                    ls = aw.clawd(a, w, t, (1, 2, 3), aw.Options())
                    self.assertEqual(len(ls), 2)
                    for x in ls:
                        self.assertLessEqual(aw.vis_len(x), w, (ph, w, t)); self.assertNotIn("…", x)
                        for ch in strip(x): self.assertNotIn(unicodedata.east_asian_width(ch), "WF")
    def scene(self, ph, ticks=300):
        return [[strip(x) for x in aw.clawd(agent("n", ph), 80, t, (1, 2, 3), aw.Options())] for t in range(0, ticks, 3)]
    def test_card_grows_by_two(self):
        n = time.time(); a = agent("t", "working"); h = lambda **o: len(aw.card(a, 60, n, 0, aw.Options(**o)))
        self.assertEqual((h() - h(clawd=False), h(clawd_size="large") - h(clawd=False)), (2, 3))
    def test_walk(self):
        f = self.scene("reading"); xs = [x[1].index("▝") for x in f]
        self.assertEqual(max(xs) - min(xs), 24); self.assertTrue(all(abs(p - q) == 1 for p, q in zip(xs, xs[1:])))
        for i in range(len(xs) - 1): self.assertEqual(f[i][0].index("⌕") > f[i][0].index("█"), xs[i + 1] > xs[i])
        self.assertNotEqual(f[0][1].strip(), f[1][1].strip())
        self.assertEqual(sum("█████" in x[0] for x in f), 5)
        self.assertNotIn("⌕", str(self.scene("working")))
    def test_props(self):
        for ph, sn in aw.SNIPPETS.items():
            f = self.scene(ph); self.assertTrue(any(sn in x[1] for x in f)); self.assertTrue(any("▌" in x[1] for x in f))
        f = self.scene("running tests")
        for i in range(3):  # each mark: bottom, top, gone
            col = f[0][0].index("█") + 5 + 1 + 2 + 2 * i
            at = [[r for r in (0, 1) if x[r][col:col + 1] == "✓"] for x in f]
            k = at.index([1]); self.assertEqual(at[k:k + 4], [[1], [0], [], [1]])
        self.assertEqual([re.sub("[^·∘○ ]", "", x[0]).strip() for x in self.scene("checking")[:4]], ["·", "· ∘", "· ∘ ○", ""])

class Colour(Classic):
    def opts(self, *argv, env=None):
        got = []; e = io.StringIO()
        with mock.patch.object(aw, "frame", lambda *a, **k: got.append(a[-1]) or []), mock.patch.object(aw, "discover"), \
             mock.patch.dict(os.environ, {"AGENT_WATCH_CLAWD_COLOR": env or ""}), mock.patch.object(sys, "argv", ["x", "--once", *argv]), \
             contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(e):
            aw.main()
        return got[0]
    def test_values(self):
        for v in ("#D97757", "D97757", "d97757", "orange", "Orange"): self.assertEqual(aw.parse_colour(v), (217, 119, 87))
        for n in "orange coral pink purple blue teal green yellow white".split():
            c = aw.parse_colour(n); self.assertTrue(len(c) == 3 and all(0 <= x <= 255 for x in c)); self.assertGreater(max(c), 150)
        self.assertEqual(len(set(aw.CLAWD_COLOURS.values())), 9)
        self.assertIsNone(aw.parse_colour("accent"))
    def test_invalid(self):
        for v in ("nope", "#12345", "12345g", "#1234567", "", "D97757\n", "+12345"):
            with self.assertRaises(SystemExit) as x: aw.parse_colour(v)
            m = str(x.exception.code); self.assertNotIn("\n", m)
            for w in ("RRGGBB", "coral", "accent"): self.assertIn(w, m)
    def test_flag_env_default(self):
        self.assertEqual(self.opts().clawd_color, (217, 119, 87)); self.assertEqual(self.opts().clawd_size, "small")
        self.assertEqual(self.opts(env="#010203").clawd_color, (1, 2, 3))
        self.assertEqual(self.opts("--clawd-color", "040506", "--clawd-size", "large", env="#010203"), aw.Options(once=True, clawd_color=(4, 5, 6), clawd_size="large"))
        with self.assertRaises(SystemExit): self.opts(env="nope")
    def test_drawn(self):
        a = agent("n", "working"); n = time.time(); acc = aw.TYPE_COLOURS["backend-developer"][0]
        for size, body in (("small", "▝▛▛▀▜▜▘"), ("large", "▝▜█████▛▘")):
            for c, want in (((1, 2, 3), (1, 2, 3)), (None, acc)):
                self.assertIn(aw.fg(*want) + body, "".join(aw.card(a, 60, n, 0, aw.Options(clawd_color=c, clawd_size=size))))

class Cards(Classic):
    def test_borders(self):
        now = time.time()
        for ph in TOOLS:
            for kw in ({}, {"end": True, "age": 10}, {"age": 700}, {"todos": TODOS}):
                for w in (40, 44, 46, 80, 120):
                    for on, size in ((True, 'small'), (True, 'large'), (False, 'small')):
                        a = agent("a title that is really far too long for the card", ph, **kw)
                        a.tests = ["dotnet  ✗0 ✓1234 ⊘0"]; a.tools = 1234
                        for t in (0, 7, 50):
                            c = aw.card(a, w, now, t, aw.Options(clawd=on, clawd_size=size))
                            self.assertEqual({aw.vis_len(x) for x in c}, {w}, (ph, kw, w))
                            self.assertTrue(all(strip(x)[-1] in "│╮╯" for x in c))
    def test_clawd_placement(self):
        n = time.time(); a = agent("t", "working")
        c = [strip(x) for x in aw.card(a, 60, n, 0, LARGE())]
        i = next(i for i, x in enumerate(c) if "▝▜█████▛▘" in x)
        self.assertEqual(c[i - 2].strip("│ "), ""); self.assertIn("working", c[i + 2])
        self.assertEqual(len(c) - len(aw.card(a, 60, n, 0, aw.Options(clawd=False))), 3)
        for st in ({"age": 700}, {"handback": True}):
            self.assertNotIn("▝▜█████▛▘", "".join(aw.card(agent("t", **st), 60, n, 0, LARGE())))

class Frame(unittest.TestCase):
    A = property(lambda s: [agent("runner"), agent("sleeper", age=700), agent("finisher", handback=True)])
    def f(self, agents, w=80, **o): return "\n".join(strip(x) for x in aw.frame(agents, w, 999, 0, False, aw.Options(**o)))
    def test_filter(self):
        t = self.f(self.A)
        self.assertIn("runner", t); self.assertNotIn("sleeper", t); self.assertNotIn("finisher", t)
        self.assertIn("1 running · 2 hidden", t); self.assertRegex(t, r"\d\d:\d\d:\d\d  ·  a: show all  ·  q to quit")
    def test_all(self):
        t = self.f(self.A, show_all=True)
        for n in ("runner", "sleeper", "finisher"): self.assertIn(n, t)
        self.assertIn("1 running · 3 shown", t); self.assertIn("a: running only  ·  q to quit", t)
    def test_empty(self):
        self.assertIn("No agents running · press a to see the last 3 h", self.f(self.A[1:]))
        self.assertIn("No agents running · use --done to see the last 1.5 h", self.f([], hours=1.5, once=True))
        self.assertIn("No subagents in this project recently.", self.f([], show_all=True))
        for x in self.f([], w=46).split("\n"): self.assertLessEqual(len(x), 46)

class PlacerT(unittest.TestCase):
    def setUp(self):
        self.calls = []; self.tab = {"layout": "splits", "is_focused": True, "windows": [{"id": 5, "is_active": True}, {"id": 9, "is_active": False}]}
        self.rc = 0
        def rc(*a):
            self.calls.append(a); return types.SimpleNamespace(returncode=self.rc, stdout="", stderr="no")
        self.looks = 0
        def win(i):
            self.looks += 1; return (self.tab, self.tab["windows"][1]) if self.tab else (None, None)
        for n, v in (("kitty_rc", rc), ("kitty_window", win)):
            p = mock.patch.object(aw, n, v); p.start(); self.addCleanup(p.stop)
    def settle(self, p, w, t=0): p.check(w, 40, t); p.check(w, 40, t + .6)
    def test_right_to_bottom(self):
        p = aw.Placer("right", 9); self.settle(p, 46); self.assertEqual(self.calls, [])
        self.settle(p, 45, 10)
        self.assertEqual(self.calls, [("focus-window", "--match", "id:9"), ("action", "layout_action", "move_to_screen_edge", "bottom"),
            ("action", "layout_action", "bias", "40"), ("focus-window", "--match", "id:5")])
        self.assertEqual(p.placement, "bottom")
    def test_bottom_to_right_hysteresis(self):
        p = aw.Placer("bottom", 9); self.settle(p, 136); self.settle(p, 164, 10); self.assertEqual(self.calls, [])
        self.settle(p, 165, 20); self.assertIn(("action", "layout_action", "bias", "34"), self.calls); self.assertEqual(p.placement, "right")
    def test_debounce(self):
        p = aw.Placer("right", 9)
        for i in range(20): p.check(30 + i % 2, 40, i * .4)
        self.assertEqual(self.looks, 0)
        p.check(31, 40, 7.7); self.assertEqual(self.looks, 0)
        p.check(31, 40, 8.2); self.assertEqual(self.looks, 1)
    def test_no_repeat(self):
        self.tab["layout"] = "fat"; p = aw.Placer("right", 9)
        for i in range(100): p.check(30, 40, i)
        self.assertEqual((self.looks, self.calls), (1, [])); self.assertTrue(p.on)
        self.tab["layout"] = "splits"; self.settle(p, 31, 200); self.assertEqual(len(self.calls), 4)
    def test_unfocused_retry(self):
        self.tab["is_focused"] = False; p = aw.Placer("right", 9); self.settle(p, 30)
        p.check(30, 40, 2.0); self.assertEqual((self.looks, self.calls), (1, []))
        self.tab["is_focused"] = True; p.check(30, 40, 2.7); self.assertEqual(len(self.calls), 4)
    def test_self_active_keeps_focus(self):
        self.tab["windows"][0]["is_active"] = False; self.tab["windows"][1]["is_active"] = True
        self.settle(aw.Placer("right", 9), 30); self.assertEqual(len(self.calls), 3)
    def test_failures_disable(self):
        self.rc = 1; p = aw.Placer("right", 9); self.settle(p, 30); self.assertFalse(p.on)
        n = len(self.calls); self.settle(p, 31, 50); self.assertEqual(len(self.calls), n)
        self.tab = None; p = aw.Placer("right", 9); self.settle(p, 30); self.assertFalse(p.on)
        with mock.patch.object(aw, "kitty_window", side_effect=OSError): 
            p = aw.Placer("right", 9); self.settle(p, 30); self.assertFalse(p.on)
    def test_partial_failure_restores_focus(self):
        def rc(*a): self.calls.append(a); return types.SimpleNamespace(returncode=int("bias" in a), stdout="", stderr="")
        with mock.patch.object(aw, "kitty_rc", rc):
            p = aw.Placer("right", 9); self.settle(p, 30)
        self.assertFalse(p.on); self.assertEqual(self.calls[-1], ("focus-window", "--match", "id:5"))

class Split(unittest.TestCase):
    def run_split(self, cols, fail=None, argv=('--split', '--done'), env=None, call=None):
        calls = []
        def rc(*a): calls.append(a); return types.SimpleNamespace(returncode=int(a[0] == fail), stdout="", stderr="boom")
        o = io.StringIO()
        with mock.patch.multiple(aw, kitty_rc=rc, kitty_socket=lambda: "unix:@k", kitty_window=lambda i: ({}, {"columns": cols}) if cols else (None, None)), \
             mock.patch.dict(os.environ, {"KITTY_WINDOW_ID": "7", "AGENT_WATCH_CLAWD_COLOR": env or ""}), mock.patch.object(sys, "argv", ["x", *argv]), contextlib.redirect_stdout(o), contextlib.redirect_stderr(o):
            try: (call or aw.split)()
            except SystemExit: pass
        return calls, o.getvalue()
    def test_split(self):
        for cols, loc, bias, where, msg in ((136, "vsplit", 34, "right", "on the right."), (135, "hsplit", 40, "bottom", "at the bottom."), (None, "vsplit", 34, "right", "on the right.")):
            c, o = self.run_split(cols)
            self.assertEqual(c[0], ("goto-layout", "--match", "window_id:7", "splits"))
            i = c[1].index("--match"); self.assertEqual(c[1][i + 1], "window_id:7")
            for x in (f"--location={loc}", f"--bias={bias}", f"--auto-place={where}", "--done", "--keep-focus"): self.assertIn(x, c[1])
            self.assertNotIn("--split", c[1]); self.assertEqual(o, f"agent-watch opened in a split {msg}\n")
        c, o = self.run_split(136, "launch"); self.assertIn("refused the split: boom", o)
        c, o = self.run_split(136, "goto-layout"); self.assertEqual(len(c), 1); self.assertIn("splits layout", o)
    def child(self, *argv, env=None):
        c, o = self.run_split(136, argv=("--split", *argv), env=env, call=aw.main)
        return list(c[1][c[1].index(next(x for x in c[1] if x.startswith("--auto-place"))) + 1:]) if len(c) > 1 else o
    def test_child_options(self):
        self.assertEqual(self.child("--clawd-color", "#112233", "--clawd-size", "large"), ["--clawd-color", "#112233", "--clawd-size", "large"])
        self.assertEqual(self.child("--clawd-color=teal", env="pink"), ["--clawd-color=teal"])
        # a kitty launch doesn't inherit this shell's environment
        self.assertEqual(self.child("--done", env="pink"), ["--done", "--clawd-color=pink"])
        self.assertEqual(self.child(), [])
        self.assertEqual(self.run_split(136, argv=("--split", "--clawd-color", "nope"), call=aw.main)[0], [])  # no pane opened
    def test_config_home_reaches_the_pane(self):
        for home, want in (("/cfg", ["--env=XDG_CONFIG_HOME=/cfg"]), ("", [])):
            with mock.patch.dict(os.environ, {"XDG_CONFIG_HOME": home}): c = self.run_split(136)[0][1]
            self.assertEqual([x for x in c[:c.index(sys.executable)] if x.startswith("--env")], want)
    def test_kitty_window(self):
        data = [{"tabs": [{"id": 1, "windows": [{"id": 5}, {"id": 9, "columns": 50}]}]}]
        with mock.patch.object(aw, "kitty_rc", lambda *a: types.SimpleNamespace(returncode=0, stdout=json.dumps(data))):
            t, w = aw.kitty_window("9"); self.assertEqual((t["id"], w["columns"]), (1, 50)); self.assertEqual(aw.kitty_window(4), (None, None))
        with mock.patch.object(aw, "kitty_rc", side_effect=OSError): self.assertEqual(aw.kitty_window(9), (None, None))
class Elapsed(unittest.TestCase):
    def test_starts_at_the_brief(self):
        now = time.time(); iso = lambda t: datetime.fromtimestamp(t, timezone.utc).isoformat()
        a = aw.Agent("/x/agent-e.jsonl")
        for old in (2700, 2000): a.consume({"type": "attachment", "timestamp": iso(now - old)})
        self.assertEqual((a.started, a.last_ts), (None, None))
        self.assertIn("  ·  –  ·  ", strip("".join(aw.card(a, 80, now, 0, aw.Options()))))
        a.consume({"type": "user", "timestamp": iso(now - 200), "message": {"content": "the brief"}})
        self.assertAlmostEqual(a.started, now - 200, places=3); self.assertEqual(a.last_ts, a.started)
        a.consume({"type": "assistant", "timestamp": iso(now - 100), "message": {"content": []}})
        a.consume({"type": "attachment", "timestamp": iso(now - 90)})
        a.consume({"type": "assistant", "timestamp": iso(now - 80), "message": {"stop_reason": "end_turn", "content": []}})
        self.assertAlmostEqual(a.started, now - 200, places=3); self.assertAlmostEqual(a.last_ts, now - 80, places=3)
        a.started, a.last_ts = round(a.started), round(a.last_ts)
        self.assertIn("2m 00s", strip("".join(aw.card(a, 80, now, 0, aw.Options()))))

# ---------- generic agent-watch ----------
import tempfile, shutil as sh, subprocess
def bash(cmd, desc=""):
    a = agent("n", "starting"); a.last_tool = ("Bash", {"command": cmd, "description": desc}); return a
def named(kind, name="n", phase="working"):
    a = agent(name, phase); a.meta["agentType"] = kind; return a
def rgbs(s): return [tuple(map(int, m)) for m in re.findall(r"\x1b\[38;2;(\d+);(\d+);(\d+)m", s)]
KINDS = ["Explore", "Plan", "general-purpose", "code-reviewer", "web-fetch", "deploy-verifier", "agent"]

class Isolated(unittest.TestCase):
    """main() with its own project directory, global config directory and environment."""
    def setUp(self):
        self.tmp = tempfile.mkdtemp(); self.addCleanup(sh.rmtree, self.tmp)
        self.proj, self.sub, self.xdg = (os.path.join(self.tmp, *p) for p in (("p",), ("p", "a", "b"), ("x",)))
        os.makedirs(self.sub); os.makedirs(self.xdg)
    def write(self, where, text):
        with open(os.path.join(self.xdg, "agent-watch.toml") if where == "global" else os.path.join(self.proj, ".agent-watch.toml"), "w") as f: f.write(text)
    def run_main(self, *argv, env=None, cwd=None):
        got = []; self.err = io.StringIO()
        with mock.patch.object(aw, "frame", lambda *a, **k: got.append(a[-1]) or []), mock.patch.object(aw, "discover"), \
             mock.patch.dict(os.environ, {"AGENT_WATCH_CLAWD_COLOR": env or "", "XDG_CONFIG_HOME": self.xdg}), \
             mock.patch.object(os, "getcwd", lambda: cwd or self.sub), mock.patch.object(sys, "argv", ["x", "--once", *argv]), \
             contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(self.err):
            aw.main()
        self.err = self.err.getvalue(); return got[0]

class TypeColours(unittest.TestCase):
    def grad(self, kind, opts=None):
        c = aw.card(named(kind), 60, time.time(), 0, opts or aw.Options(clawd=False)); return rgbs(c[0])[0]
    def test_distinct_and_readable(self):
        got = [self.grad(k) for k in KINDS[:6]]
        for i, p in enumerate(got):
            self.assertGreater(max(p), 140, p)
            for q in got[i + 1:]: self.assertGreater(sum(abs(x - y) for x, y in zip(p, q)), 40, (p, q))
        for i in range(500):
            a, b = aw.type_look(f"type-{i}", aw.Options())[0]
            for c in (a, b): self.assertGreater(.2126 * c[0] + .7152 * c[1] + .0722 * c[2], 85, c)
            self.assertNotEqual(a, b)
    def test_stable_across_processes(self):
        src = ("import importlib.machinery as m, importlib.util as u, sys; sys.dont_write_bytecode = True; l = m.SourceFileLoader('aw', sys.argv[1]);"
               "aw = u.module_from_spec(u.spec_from_loader('aw', l)); sys.modules['aw'] = aw; l.exec_module(aw);"
               "print(aw.type_look('Explore', aw.Options()), aw.look('Explore', 'abc'), aw.rarity('abc', 0.5))")
        got = {subprocess.run([sys.executable, "-c", src, PATH], env={"PYTHONHASHSEED": seed}, capture_output=True, text=True).stdout for seed in "123"}
        self.assertEqual(len(got), 1); self.assertIn("Look(", got.pop())
    def test_builtin_and_grey(self):
        self.assertEqual(self.grad("backend-developer"), (52, 211, 190)); self.assertEqual(self.grad("frontend-developer"), (192, 132, 252))
        self.assertEqual(self.grad("agent"), (148, 163, 184)); a = named(""); self.assertEqual(aw.type_look(a.kind, aw.Options())[0], aw.DEFAULT_GRAD)
    def test_config_wins(self):
        o = aw.Options(clawd=False, types={"Explore": {"colors": ((1, 2, 3), (4, 5, 6))}, "backend-developer": {"colors": ((7, 8, 9), (7, 8, 9)), "label": "be"}})
        self.assertEqual(self.grad("Explore", o), (1, 2, 3)); self.assertEqual(self.grad("backend-developer", o), (7, 8, 9))

class Phases(unittest.TestCase):
    def test_running_tests(self):
        for c in ("pytest", "pytest -q tests/", "python -m pytest -x", "python3 -m pytest", "jest", "npx jest --ci", "npx vitest run", "yarn test", "pnpm test", "pnpm run test",
                  "bun test", "go test ./...", "cargo test --all", "mvn test", "mvn -q -pl core verify", "./mvnw verify", "gradle test", "./gradlew test", "./gradlew :app:test",
                  "dotnet test Broom.sln", "npm test", "npm run test", "npm run test:unit", "rspec", "bundle exec rspec spec/", "vendor/bin/phpunit", "phpunit", "mix test",
                  "cd /a/b && CI=1 timeout 60 pytest -q | tail -5", "uv run pytest", ".venv/bin/pytest", "node_modules/.bin/jest", "docker compose exec api pytest -q",
                  "bash -c 'go test ./...'", "ruff check . && pytest", "(cd web && yarn test)", "npm --prefix web test"):
            self.assertEqual(bash(c).phase(), "running tests", c)
    def test_not_running_tests(self):
        for c in ("pip install pytest", "cat pytest.ini", "grep -rE 'jest|pytest|rspec' .", "npm install --save-dev jest", "go testify", "cat jest.config.js", "git commit -m 'go test'",
                  "ls tests/pytest", "gradle clean", "mvn -DskipTests package"):
            self.assertEqual(bash(c).phase(), "working", c)
        self.assertEqual(bash("./gradlew assemble -x test").phase(), "working")
    def test_long_command_is_quick(self):
        t = time.time(); self.assertEqual(bash("gradle " + "a.b:" * 20000).phase(), "working"); self.assertEqual(bash("npm " + "a -b c " * 20000).phase(), "working"); self.assertLess(time.time() - t, 1)
    def test_checking(self):
        for c in ("ruff check .", "mypy src", "uv run mypy .", "npx eslint src", "tsc --noEmit", "npx tsc -p .", "cargo check", "cargo clippy -- -D warnings", "go vet ./...",
                  "golangci-lint run", "npm run typecheck", "dotnet build", "go build ./...", "pyright"):
            self.assertEqual(bash(c).phase(), "checking", c)
        for c in ("cat tsc.log", "pip install ruff mypy"): self.assertEqual(bash(c).phase(), "working", c)
    def test_extra_commands(self):
        a = bash("make check"); self.assertEqual(a.phase(), "working")
        self.assertEqual(a.phase(("make check",)), "running tests"); self.assertEqual(bash("just   test").phase((r"just\s+test",)), "running tests")
        self.assertEqual(bash("run (x").phase(("run (x",)), "running tests"); self.assertEqual(bash("ls").phase(("make check",)), "working")
        self.assertIn("running tests", strip("".join(aw.card(a, 60, time.time(), 0, aw.Options(extra_tests=("make check",))))))

class Parsers(unittest.TestCase):
    def check(self, text, want):
        a = agent("n"); a.read_result({"content": text}); self.assertEqual(a.tests, [want] if want else [])
    def test_pytest(self):
        self.check("============ test session starts ============\ncollected 47 items\n\ntests/test_a.py ....F.s [100%]\n\n=== short test summary info ===\nFAILED tests/test_a.py::test_x - assert 1 == 2\n======== 2 failed, 42 passed, 3 skipped, 1 warning in 75.31s (0:01:15) ========\n", "pytest  ✗2 ✓42 ⊘3")
        self.check("..F\n3 passed, 1 failed in 0.12s\n", "pytest  ✗1 ✓3 ⊘0")
        self.check("\x1b[32m======= \x1b[32m\x1b[1m5 passed\x1b[0m, \x1b[33m1 skipped\x1b[0m\x1b[32m in 0.02s\x1b[0m\x1b[32m =======\x1b[0m", "pytest  ✗0 ✓5 ⊘1")
        self.check("==== 4 passed, 2 errors in 1.20s ====", "pytest  ✗2 ✓4 ⊘0")
        self.check("the docs say 3 passed, 1 failed", None); self.check("==== no tests ran in 0.01s ====", None)
    def test_jest(self):
        self.check("PASS src/a.test.js\nFAIL src/b.test.js\n\nTest Suites: 1 failed, 1 passed, 2 total\nTests:       1 failed, 2 skipped, 12 passed, 15 total\nSnapshots:   0 total\nTime:        1.52 s\n", "jest  ✗1 ✓12 ⊘2")
        self.check("Test Suites: 3 passed, 3 total\nTests:       9 passed, 9 total\n", "jest  ✗0 ✓9 ⊘0")
    def test_go(self):
        self.check("--- FAIL: TestAdd (0.00s)\n    add_test.go:9: got 3\nFAIL\nFAIL\texample.com/m/add\t0.003s\nok  \texample.com/m/sub\t0.012s\nok  \texample.com/m/mul\t(cached)\tcoverage: 80.0% of statements\n?   \texample.com/m/cmd\t[no test files]\nFAIL\texample.com/m/bad [build failed]\nFAIL\n", "go  ✗2 ✓2 ⊘1")
        self.check("ok 1 - a tap test\nFAIL\n", None)
    def test_cargo(self):
        self.check("running 6 tests\ntest result: FAILED. 4 passed; 1 failed; 1 ignored; 0 measured; 0 filtered out; finished in 0.00s\n\n   Doc-tests x\ntest result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.31s\n", "cargo  ✗1 ✓6 ⊘1")
    def test_surefire(self):
        self.check("[INFO] Running com.x.ATest\n[INFO] Tests run: 3, Failures: 0, Errors: 0, Skipped: 0, Time elapsed: 0.05 s - in com.x.ATest\n[ERROR] Tests run: 7, Failures: 1, Errors: 1, Skipped: 2, Time elapsed: 0.1 s <<< FAILURE! - in com.x.BTest\n[INFO] Results:\n[ERROR] Tests run: 10, Failures: 1, Errors: 1, Skipped: 2\n[INFO] BUILD FAILURE\n", "maven  ✗2 ✓6 ⊘2")
        self.check("com.x.ATest > a PASSED\nTests run: 4, Failures: 0, Errors: 0, Skipped: 1, Time elapsed: 0.05 sec\n", "maven  ✗0 ✓3 ⊘1")
    def test_kept(self):
        self.check("Passed!  - Failed:     0, Passed:   153, Skipped:     2, Total:   155, Duration: 2 s - X.dll (net10.0)", "dotnet  ✗0 ✓153 ⊘2")
        self.check(" Test Files  2 passed (2)\n      Tests  1 failed | 31 passed (32)\n", "vitest  ✗1 ✓31"); self.check("      Tests  31 passed (31)\n", "vitest  ✗0 ✓31")
    def test_latest_wins_and_quiet_output_keeps_it(self):
        a = agent("n"); a.read_result({"content": "==== 1 failed in 0.1s ===="}); a.read_result({"content": [{"type": "text", "text": "hello"}]})
        self.assertEqual(a.tests, ["pytest  ✗1 ✓0 ⊘0"])

class Labels(unittest.TestCase):
    def sub(self, kind, w=80, **o): return strip(aw.card(named(kind), w, time.time(), 0, aw.Options(**o))[2]).strip("│ ")
    def test_as_is(self): self.assertTrue(self.sub("backend-developer").startswith("backend-developer  ·  "))
    def test_config_label(self): self.assertTrue(self.sub("backend-developer", types={"backend-developer": {"label": "backend"}}).startswith("backend  ·  "))
    def test_cut_only_when_too_long(self):
        self.assertTrue(self.sub("a" * 36, 40).startswith("a" * 36)); s = self.sub("a" * 37, 40); self.assertEqual(s, "a" * 35 + "…")
    def test_elapsed_stays_visible(self):
        a = named("frontend-developer"); a.meta["model"] = "claude-sonnet-5-5"
        s = strip(aw.card(a, 44, time.time(), 0, aw.Options())[2]); self.assertRegex(s, r"frontend-developer  ·  12m 3\ds")

class Config(Isolated):
    G = 'hours = 6\nclawd = false\nclawd_size = "large"\nclawd_color = "teal"\nrare_rate = 0.5\n[types.x]\nlabel = "ex"\ncolors = ["#010203", "#040506"]\n[tests]\nextra_commands = ["make check"]\n'
    def test_none_gives_defaults(self):
        self.assertEqual(self.run_main(), aw.Options(once=True)); self.assertEqual(self.err, ""); o = aw.Options()
        self.assertEqual((o.hours, o.clawd, o.clawd_size, o.clawd_color, o.rare_rate), (3, True, "small", (217, 119, 87), .04))
    def test_global(self):
        self.write("global", self.G); o = self.run_main()
        self.assertEqual((o.hours, o.clawd, o.clawd_size, o.clawd_color, o.rare_rate), (6, False, "large", (79, 209, 197), .5))
        self.assertEqual(o.types, {"x": {"label": "ex", "colors": ((1, 2, 3), (4, 5, 6))}}); self.assertEqual(o.extra_tests, ("make check",)); self.assertEqual(self.err, "")
    def test_project_over_global(self):
        self.write("global", self.G); self.write("project", 'hours = 1.5\nclawd = true\n[types.x]\ncolors = ["#ffffff"]\n[types.y]\nlabel = "why"\n'); o = self.run_main()
        self.assertEqual((o.hours, o.clawd, o.clawd_size), (1.5, True, "large"))
        self.assertEqual(o.types, {"x": {"label": "ex", "colors": ((255,) * 3, (255,) * 3)}, "y": {"label": "why"}})
    def test_nearest_parent(self):
        self.write("project", "hours = 9\n")
        with open(os.path.join(self.sub, ".agent-watch.toml"), "w") as f: f.write("hours = 2\n")
        self.assertEqual(self.run_main().hours, 2); self.assertEqual(self.run_main(cwd=self.proj).hours, 9); self.assertEqual(self.run_main(cwd=self.tmp).hours, 3)
    def test_env_and_cli(self):
        self.write("global", self.G); self.write("project", 'clawd_color = "pink"\n')
        self.assertEqual(self.run_main().clawd_color, (244, 143, 177)); self.assertEqual(self.run_main(env="#010203").clawd_color, (1, 2, 3))
        o = self.run_main("--clawd-color", "accent", "--clawd-size", "small", "--hours", "4", "--clawd", env="#010203")
        self.assertEqual((o.clawd_color, o.clawd_size, o.hours, o.clawd), (None, "small", 4, True))
    def test_no_clawd_flag(self):
        self.write("project", "clawd = true\n"); self.assertFalse(self.run_main("--no-clawd").clawd)
    def test_malformed(self):
        for bad in (b"hours = = 3\n", b"\xff\xfe"):
            self.write("global", "hours = 7\n")
            with open(os.path.join(self.proj, ".agent-watch.toml"), "wb") as f: f.write(bad)
            self.assertEqual(self.run_main().hours, 7); self.assertEqual(self.err.count("\n"), 1); self.assertIn(".agent-watch.toml", self.err)
    def test_unknown_keys(self):
        self.write("project", "hours = 2\nnope = 1\n[types.x]\nshoe = 3\n[other]\na = 1\n"); self.assertEqual(self.run_main(), aw.Options(once=True, hours=2, types={"x": {}})); self.assertEqual(self.err, "")
    def test_bad_values(self):
        self.write("project", 'hours = "x"\nclawd = 1\nclawd_size = "huge"\nclawd_color = "nope"\nrare_rate = 4\ntypes = 3\n[tests]\nextra_commands = "make"\n')
        self.assertEqual(self.run_main(), aw.Options(once=True)); self.assertEqual(self.err.count("\n"), 1)
        for k in ("hours", "clawd_size", "clawd_color", "rare_rate", "types", "extra_commands"): self.assertIn(k, self.err)
        self.write("project", 'clawd_size = "large"\n[types.x]\ncolors = ["#zz"]\nlabel = "ok"\n'); o = self.run_main()
        self.assertEqual((o.clawd_size, o.types), ("large", {"x": {"label": "ok"}})); self.assertIn("types.x.colors", self.err)
    def test_force_rare_flag(self): self.assertEqual(self.run_main("--force-rare", "ghost").force_rare, "ghost")

IDS = [f"a{i:016x}" for i in range(10_000)]
class Look(unittest.TestCase):
    def art(self, a, tick=0, w=60, **o): return aw.clawd(a, w, tick, (1, 2, 3), aw.Options(**o))
    def test_same_agent_same_sprite(self):
        for t in range(50): self.assertEqual(self.art(named("Explore", "q"), t), self.art(named("Explore", "q"), t))
    def test_agents_differ(self):
        for size in ("small", "large"):
            self.assertGreaterEqual(len({"\n".join(map(strip, self.art(named("Explore", i), clawd_size=size))) for i in IDS[:20]}), 15)
    def test_types_differ(self):
        seen = {aw.look(f"t{i}", "same").species for i in range(100)}
        self.assertEqual(seen, set(aw.SPECIES)); self.assertGreaterEqual(len(seen), 5)
        for size in ("small", "large"):
            heads = set()
            for s in aw.SPECIES:
                with mock.patch.object(aw, "look", lambda *_: aw.Look(species=s)): heads.add(strip(self.art(named("x"), clawd_size=size)[0]))
            self.assertEqual(len(heads), len(aw.SPECIES))
        self.assertEqual(aw.look("Explore", "a").species, aw.look("Explore", "b").species)
    def test_every_combination_fits(self):
        looks = [aw.Look(s, e, r, l, p) for s in aw.SPECIES for e, r, l, p in [(i % len(aw.EYES), i % len(aw.ARMS), i % len(aw.LEGS["small"]), i % len(aw.EXTRAS)) for i in range(12)]]
        self.assertEqual({x.extra for x in looks}, set(range(len(aw.EXTRAS))))
        for i, lk in enumerate(looks):
            for rare in (None, aw.TIERS[i % 3]):
                with mock.patch.object(aw, "look", lambda *_: lk):
                    for ph in TOOLS:
                        a = agent("n", ph)
                        for size, rows in (("small", 2), ("large", 3)):
                            for w in (30, 46, 80):
                                for t in range(0, 200, 1 if i % 12 == 0 else 7):
                                    ls = aw.clawd(a, w, t, (1, 2, 3), aw.Options(clawd_size=size, force_rare=rare)); self.assertEqual(len(ls), rows)
                                    for x in ls:
                                        self.assertLessEqual(aw.vis_len(x), w, (lk, ph, w, t, rare)); self.assertNotIn("…", x)
    def test_scenes_keep_their_props(self):
        for s in aw.SPECIES:
            for extra in range(len(aw.EXTRAS)):
                with mock.patch.object(aw, "look", lambda *_: aw.Look(species=s, extra=extra)):
                    for size in ("small", "large"):
                        for ph, want in (("reading", "⌕"), ("writing code", "return sweep(dust)"), ("running tests", "✓"), ("checking", "· ∘ ○")):
                            self.assertIn(want, strip("\n".join("\n".join(self.art(agent("n", ph), t, clawd_size=size)) for t in range(90))), (s, extra, size, ph))
    def test_card_borders(self):
        for i in IDS[:12]:
            for k in KINDS + ["a-very-long-agent-type-name-that-does-not-fit-anywhere"]:
                for w in (40, 46, 80):
                    for tier in (None, *aw.TIERS):
                        c = aw.card(named(k, i, "reading"), w, time.time(), int(i[1:], 16) * 7, aw.Options(force_rare=tier))
                        self.assertEqual({aw.vis_len(x) for x in c}, {w})

class Rare(unittest.TestCase):
    def test_share(self):
        for rate in (.04, .5):
            got = [aw.rarity(i, rate) for i in IDS]; rares = [g for g in got if g]; n = len(rares)
            self.assertAlmostEqual(n / len(IDS), rate, delta=.25 * rate if rate < .1 else .02)
            for tier, share in (("shiny", .7), ("cosmic", .2), ("ghost", .1)): self.assertAlmostEqual(rares.count(tier) / n, share, delta=.07)
        self.assertEqual({aw.rarity(i, 0) for i in IDS}, {None}); self.assertNotIn(None, {aw.rarity(i, 1) for i in IDS})
    def test_badge(self):
        n = time.time(); sub = lambda w=80, **o: strip(aw.card(named("Explore"), w, n, 0, aw.Options(**o))[2])
        for t in ("shiny", "cosmic", "ghost"):
            self.assertIn(f"Explore ✦ {t}  ·  ", sub(force_rare=t)); self.assertNotIn(t, sub(force_rare=t, clawd=False)); self.assertNotIn("✦", sub(rare_rate=0))
            self.assertIn(f"… ✦ {t}", strip(aw.card(named("a" * 60), 40, n, 0, aw.Options(force_rare=t))[2]))
        self.assertIn("✦", sub(rare_rate=1))
    def test_overrides_colour_not_no_clawd(self):
        a = named("Explore"); n = time.time(); mine = aw.fg(9, 8, 7)
        for t in aw.TIERS:
            art = lambda k: "".join(aw.clawd(a, 60, k, (1, 2, 3), aw.Options(clawd_color=(9, 8, 7), force_rare=t)))
            self.assertNotIn(mine, art(0)); self.assertGreater(len({tuple(rgbs(art(k))) for k in range(0, 60, 3)}), 3)
        h = lambda **o: len(aw.card(a, 60, n, 0, aw.Options(**o))); self.assertEqual(h(clawd=False, force_rare="shiny"), h() - 2)
    def test_effects(self):
        art = lambda t, k: aw.clawd(agent("n", "checking"), 60, k, (1, 2, 3), aw.Options(force_rare=t))
        self.assertGreater(len(set(rgbs(art("shiny", 0)[0]))), 3); self.assertGreater(len(set(rgbs(art("cosmic", 0)[0]))), 3)
        spark = [any(c in strip("".join(art("cosmic", k))) for c in "✦✧") for k in range(300)]; self.assertTrue(any(spark)); self.assertFalse(all(spark))
        glow = [max(max(c) for c in rgbs(art("ghost", k)[1])) for k in range(300)]; self.assertLess(max(glow), 190); self.assertLess(min(glow), 75)

class NoKitty(unittest.TestCase):
    def go(self, tty, env, path=None):
        o = io.StringIO(); e = io.StringIO(); calls = []
        clean = {k: v for k, v in os.environ.items() if k not in ("TERM", "KITTY_WINDOW_ID", "KITTY_LISTEN_ON")}
        with mock.patch.dict(os.environ, {**clean, **env}, clear=True), mock.patch.object(aw, "kitty_socket", lambda: None), mock.patch.object(os, "isatty", lambda fd: tty), \
             mock.patch.object(aw, "kitty_rc", lambda *a: calls.append(a) or types.SimpleNamespace(returncode=1, stdout="", stderr="x")), mock.patch.object(aw.shutil, "which", lambda *_: path), \
             contextlib.redirect_stdout(o), contextlib.redirect_stderr(e), self.assertRaises(SystemExit) as x: aw.split()
        self.assertEqual(x.exception.code, 1); return e.getvalue(), calls
    def test_other_terminal(self):
        for tty in (True, False):
            m, calls = self.go(tty, {"TERM": "xterm-256color"}, "/bin/agent-watch"); self.assertEqual(calls, [])
            self.assertIn("in a pane of your terminal", m); self.assertIn("tmux split-window -h agent-watch\n", m); self.assertNotIn("listen_on", m); self.assertLessEqual(m.count("\n"), 5)
    def test_kitty_without_socket(self):
        m, calls = self.go(False, {"TERM": "xterm-kitty"}, "/bin/agent-watch"); self.assertEqual(calls, [])
        self.assertIn("tmux split-window -h agent-watch", m); self.assertIn("listen_on unix:@kitty", m)
        m, calls = self.go(True, {"TERM": "xterm-kitty"}); self.assertEqual(calls[0][0], "goto-layout"); self.assertIn("listen_on", m)  # the terminal itself may answer
    def test_not_on_path(self):
        m, _ = self.go(True, {"TERM": "xterm"}); self.assertIn("tmux split-window -h " + os.path.abspath(aw.__file__), m)

class Follow(unittest.TestCase):
    """A split pane follows the Claude session of the window it was opened from."""
    def win(self, *procs):
        return ({}, {"id": 7, "foreground_processes": [{"pid": i, "cmdline": c, "cwd": d} for i, (c, d) in enumerate(procs)]})
    def test_slugs_match_claude_code(self):
        tmp = tempfile.mkdtemp(); self.addCleanup(sh.rmtree, tmp)
        for d in ("-home-u-Projects-marble-mobile", "-home-u-Projects"): os.makedirs(os.path.join(tmp, d))
        with mock.patch.object(aw, "PROJECTS", tmp):
            self.assertEqual(aw.project_dirs(False, "/home/u/Projects/marble_mobile"), [os.path.join(tmp, "-home-u-Projects-marble-mobile")])
            self.assertEqual(aw.project_dirs(False, "/home/u/Projects/my.site"), [os.path.join(tmp, "-home-u-Projects")])
            with mock.patch.object(os, "getcwd", lambda: "/home/u/Projects/marble_mobile"):
                self.assertEqual(aw.project_dirs(False), [os.path.join(tmp, "-home-u-Projects-marble-mobile")])
    def test_session_cwd(self):
        cases = ((self.win((["claude"], "/p/broom"), (["/usr/bin/uv", "tool"], "/p/broom")), "/p/broom"),
                 (self.win((["node", "/x/node_modules/@anthropic-ai/claude-code/cli.js"], "/p/mug")), "/p/mug"),
                 (self.win((["/home/u/.local/bin/claude", "--resume"], "/p/a")), "/p/a"),
                 (self.win((["fish"], "/p/broom")), None),
                 (self.win((["python3", "/x/claude-notes.py"], "/p/x")), None),
                 ((None, None), aw.CLOSED))
        for answer, want in cases:
            with mock.patch.object(aw, "kitty_window", lambda i, a=answer: a): self.assertEqual(aw.session_in("7")[0], want)
    def test_follower_reports_changes(self):
        seq = iter(["/p/broom", "/p/broom", None, "/p/desk", aw.CLOSED])
        with mock.patch.object(aw, "session_in", lambda i: (next(seq), 5)):
            f = aw.Follower("7")
            self.assertTrue(f.poll(100)); self.assertEqual(f.project, "/p/broom")
            self.assertFalse(f.poll(101))  # too soon: not asked
            self.assertFalse(f.poll(104)); self.assertEqual(f.project, "/p/broom")
            self.assertTrue(f.poll(108)); self.assertIsNone(f.project); self.assertIn("No Claude session", f.note())
            self.assertTrue(f.poll(112)); self.assertEqual(f.project, "/p/desk"); self.assertIsNone(f.note())
            self.assertTrue(f.poll(116)); self.assertIsNone(f.project); self.assertIn("closed", f.note())
    def test_first_poll_always_counts(self):
        with mock.patch.object(aw, "session_in", lambda i: (None, None)):
            f = aw.Follower("7"); self.assertTrue(f.poll(5)); self.assertIsNone(f.project)
    def test_header_names_the_project(self):
        out = "\n".join(strip(x) for x in aw.frame([], 80, 99, 0, False, aw.Options(), project="/p/lamp-pi"))
        self.assertIn("lamp-pi · 0 running", out)
        out = "\n".join(strip(x) for x in aw.frame([agent("a")], 80, 99, 0, False, aw.Options(), note="No Claude session in this window."))
        self.assertIn("No Claude session in this window.", out); self.assertNotIn("Do something", out)
    def test_split_follows_its_window(self):
        calls = []
        def rc(*a): calls.append(a); return types.SimpleNamespace(returncode=0, stdout="", stderr="")
        with mock.patch.multiple(aw, kitty_rc=rc, kitty_socket=lambda: "unix:@k", kitty_window=lambda i: ({}, {"columns": 200})), \
             mock.patch.dict(os.environ, {"KITTY_WINDOW_ID": "7"}), mock.patch.object(sys, "argv", ["x", "--split"]), contextlib.redirect_stdout(io.StringIO()):
            aw.split()
        self.assertIn("--follow=7", calls[1])
    def test_main_switches_project(self):
        states = iter(["/p/one", "/p/two"])
        seen = []
        with mock.patch.object(aw, "session_in", lambda i: (next(states, "/p/two"), 5)), \
             mock.patch.object(aw, "project_dirs", lambda all_projects, path=None: ["dir:" + str(path)]), \
             mock.patch.object(aw, "discover", lambda agents, dirs, hours: seen.append(list(dirs))), \
             mock.patch.object(aw, "frame", lambda *a, **k: seen.append(k.get("project")) or []), \
             mock.patch.object(sys, "argv", ["x", "--once", "--follow=7"]), contextlib.redirect_stdout(io.StringIO()):
            aw.main()
        self.assertEqual(seen, [["dir:/p/one"], "/p/one"])

class Accessories(unittest.TestCase):
    """Hats and glasses: an agent's id decides, like its other traits."""
    SIZES = (("small", 2, 7), ("large", 3, 9))
    def art(self, look, ph="working", t=0, w=60, **o):
        with mock.patch.object(aw, "look", lambda *_: look): return aw.clawd(agent("n", ph), w, t, (1, 2, 3), aw.Options(**{"rare_rate": 0, **o}))
    def test_shares(self):
        looks = [aw.look("Explore", i) for i in IDS]
        for what, options in (("hat", aw.HATS), ("glasses", aw.GLASSES)):
            got = [getattr(x, what) for x in looks]; self.assertAlmostEqual(got.count("") / len(IDS), 2 / 3, delta=.03)
            self.assertEqual(set(got), {"", *options})
            for o in options: self.assertAlmostEqual(got.count(o) / len(IDS), 1 / 3 / len(options), delta=.02)
        self.assertAlmostEqual(sum(bool(x.hat and x.glasses) for x in looks) / len(IDS), 1 / 9, delta=.02)  # independent
        aw.look.cache_clear(); self.assertEqual([aw.look("Explore", i) for i in IDS[:200]], looks[:200])
    def test_other_traits_unchanged(self):
        was = {"Explore": ("pup", 0, 0, 0, 1), "Plan": ("bot", 0, 1, 0, 1), "backend-developer": ("classic", 1, 2, 0, 0),
               "agent": ("cat", 3, 2, 1, 0), "web-fetch": ("cat", 3, 0, 2, 2), "x": ("classic", 2, 1, 1, 0)}
        for i, (kind, want) in enumerate(was.items()):
            x = aw.look(kind, IDS[i]); self.assertEqual((x.species, x.eyes, x.arms, x.legs, x.extra), want)
    def test_hat_art(self):
        for name, hat in aw.HATS.items():
            for size, _, wide in self.SIZES:
                self.assertEqual(len(hat[size]), wide, name)
                self.assertEqual((hat[size][0], hat[size][-1]), (" ", " "), name)
        for c in "".join(h[s] for h in aw.HATS.values() for s in h) + "".join("".join(g) for g in aw.GLASSES.values()):
            self.assertNotIn(unicodedata.east_asian_width(c), "WF")
    def test_glasses_replace_the_eyes(self):
        for species in aw.SPECIES:
            for size, rows, _ in self.SIZES:
                head = aw.SPECIES[species][size]; places = (head.index("{}"), head.rindex("{}") - 1)
                for name, (lens, closed) in aw.GLASSES.items():
                    for eyes in range(len(aw.EYES[size])):
                        for t, want in ((0, lens), (57, closed)):  # 57: a blink
                            ls = self.art(aw.Look(species, eyes, glasses=name), "checking", t, clawd_size=size); self.assertEqual(len(ls), rows)
                            plain = self.art(aw.Look(species, eyes), "checking", t, clawd_size=size)
                            row, bare = strip(ls[0])[1:], strip(plain[0])[1:]
                            self.assertEqual([row[p] for p in places], [want] * 2, (species, size, name, t))
                            same = lambda r: [c for i, c in enumerate(r) if i not in places]
                            self.assertEqual(same(row), same(bare)); self.assertEqual(ls[1:], plain[1:])
    def test_hat_adds_only_a_row(self):
        for i, name in enumerate(aw.HATS):
            for size, rows, _ in self.SIZES:
                for tier in (None, *aw.TIERS):
                    for ph in TOOLS:
                        for w in (30, 46, 80):
                            for t in range(i, 200, 7):
                                bare = aw.Look(extra=i % len(aw.EXTRAS)); hat = aw.Look(extra=bare.extra, hat=name)
                                o = dict(clawd_size=size, force_rare=tier); ls = self.art(hat, ph, t, w, **o)
                                self.assertEqual(len(ls), rows + 1); self.assertEqual(ls[1:], self.art(bare, ph, t, w, **o))
                                self.assertLessEqual(aw.vis_len(ls[0]), w); self.assertNotIn("…", ls[0])
    def test_hat_walks_along(self):
        for name, hat in aw.HATS.items():
            for size, _, _ in self.SIZES:
                art, xs = hat[size], set()
                for t in range(0, 200, 3):
                    ls = [strip(l) for l in self.art(aw.Look(hat=name), "reading", t, clawd_size=size)]
                    x = re.search("[█▐]", ls[1]).start() - 1; xs.add(x)
                    self.assertEqual(ls[0].index(art.strip()) - (len(art) - len(art.lstrip())), x, (name, size, t))
                self.assertEqual(max(xs) - min(xs), 24)
    def test_hat_colours(self):
        for name in aw.HATS:
            lk = aw.Look(hat=name); o = dict(clawd_color=(9, 8, 7))
            self.assertEqual(set(rgbs(self.art(lk, **o)[0])), {(1, 2, 3)})
            for tier in aw.TIERS:
                seen = set()
                for t in range(0, 60, 3):
                    got = set(rgbs(self.art(lk, t=t, force_rare=tier, **o)[0])); self.assertTrue(got)
                    self.assertFalse(got & {(1, 2, 3), (9, 8, 7)}); seen |= got
                self.assertGreater(len(seen), 3)
    def test_sparkles_beside_the_hat(self):
        for name, hat in aw.HATS.items():
            for size, _, _ in self.SIZES:
                spark = 0
                for t in range(0, 600, 3):
                    row = strip(self.art(aw.Look(hat=name), "checking", t, clawd_size=size, force_rare="cosmic")[0])
                    self.assertIn(hat[size].strip(), row); self.assertEqual(re.sub("[✦✧·]", " ", row).rstrip(), " " + hat[size].rstrip())
                    spark += bool(re.search("[✦✧·]", row))
                self.assertTrue(0 < spark < 200, (name, size, spark))
    def test_off(self):
        lk = aw.Look("cat", 1, 2, 1, 3)
        for hat in ("", *aw.HATS):
            for glasses in ("", *aw.GLASSES):
                for ph in TOOLS:
                    worn = aw.Look("cat", 1, 2, 1, 3, hat, glasses)
                    self.assertEqual(self.art(worn, ph, 57, accessories=False), self.art(lk, ph, 57))
    def test_cards(self):
        now = time.time()
        for hat in aw.HATS:
            for glasses in ("", *aw.GLASSES):
                for tier in (None, *aw.TIERS):
                    for size, rows, _ in self.SIZES:
                        with mock.patch.object(aw, "look", lambda *_: aw.Look(hat=hat, glasses=glasses)):
                            for w in (40, 46, 80):
                                h = lambda **o: aw.card(agent("n", "reading"), w, now, 57, aw.Options(clawd_size=size, force_rare=tier, **o))
                                self.assertEqual({aw.vis_len(x) for x in h()}, {w})
                                self.assertEqual((len(h()) - len(h(clawd=False)), len(h(accessories=False)) - len(h(clawd=False))), (rows + 1, rows))

class AccessoriesSwitch(Isolated):
    def test_default(self): self.assertIs(self.run_main().accessories, True); self.assertIs(aw.Options().accessories, True)
    def test_files(self):
        self.write("global", "accessories = false\n"); self.assertIs(self.run_main().accessories, False)
        self.write("project", "accessories = true\n"); self.assertIs(self.run_main().accessories, True); self.assertEqual(self.err, "")
        self.write("global", "accessories = true\n"); self.write("project", "accessories = false\n"); self.assertIs(self.run_main().accessories, False)
    def test_flags_win(self):
        self.write("project", "accessories = true\n"); self.assertIs(self.run_main("--no-accessories").accessories, False)
        self.write("project", "accessories = false\n"); self.assertIs(self.run_main("--accessories").accessories, True)
    def test_bad_value(self):
        self.write("project", "accessories = 1\n"); self.assertIs(self.run_main().accessories, True); self.assertIn("accessories", self.err)
    def test_reaches_the_pane(self): self.assertEqual(Split("test_split").child("--no-accessories"), ["--no-accessories"])
    def test_help(self):
        o = io.StringIO()
        with mock.patch.object(sys, "argv", ["agent-watch", "--help"]), contextlib.redirect_stdout(o), self.assertRaises(SystemExit): aw.main()
        for want in ("agent-watch --no-accessories", "accessories = true", "hats", "glasses"): self.assertIn(want, o.getvalue())

class Pixel(unittest.TestCase):
    """clawd_style = "pixel": an image of him at work instead of the text sprite and its props."""
    CELL = (10, 20)
    def canvas(self, cell=None):
        c = aw.Sprites(); c.cell = cell or self.CELL; return c
    def opts(self, canvas, **o): return aw.Options(**{"clawd_style": "pixel", "sprites": canvas, "rare_rate": 0, **o})
    def placed(self, graphics):
        """(row, column, image, placement, X, Y) of everything drawn, in screen cells and pixels."""
        return [tuple(map(int, m)) for m in re.findall(r"\x1b\[(\d+);(\d+)H\x1b_Ga=p,i=(\d+),p=(\d+),X=(\d+),Y=(\d+)", graphics)]
    def draw(self, canvas, a, tick=0, w=60, look=None, height=99, **o):
        canvas.clock = tick
        with mock.patch.object(aw, "look", (lambda *_: look) if look else aw.look):
            return canvas.flush(aw.card(a, w, time.time(), int(tick), self.opts(canvas, **o)), height)
    def test_same_room_as_text(self):
        for hat in ("", "crown"):
            for size in aw.SIZES:
                for ph in TOOLS:
                    for w in (40, 46, 80):
                        for tier in (None, "cosmic"):
                            for tick in (0, 20, 57, 100):
                                lk = aw.Look(hat=hat, extra=1); a = agent("n", ph); o = dict(clawd_size=size, force_rare=tier)
                                lines, g = self.draw(self.canvas(), a, tick, w, lk, **o)
                                with mock.patch.object(aw, "look", lambda *_: lk): text = aw.card(a, w, time.time(), tick, aw.Options(**o))
                                self.assertEqual(len(lines), len(text)); self.assertEqual({aw.vis_len(x) for x in lines}, {w})
                                self.assertNotIn("\x1b_G", "".join(lines)); self.assertEqual(len(self.placed(g)), 1)
                                self.assertNotRegex(strip("\n".join(lines)), "[▛▜▙▟▝▘]")  # no text sprite under the image
    def test_no_text_beside_the_image(self):
        """The scene shows it all: no typed snippets, check marks, thoughts or carried items."""
        for ph in TOOLS:
            for size, rows in (("small", 2), ("large", 3)):
                for t in range(0, 90, 2):
                    c = self.canvas(); c.clock = t
                    with mock.patch.object(aw, "look", lambda *_: aw.Look(extra=1 + t % 3)): ls = aw.clawd(agent("n", ph), 60, t, (1, 2, 3), self.opts(c, clawd_size=size))
                    self.assertEqual(len(ls), rows); self.assertEqual(re.sub(aw.CODES, "", "".join(ls)).strip(), "", (ph, t))
    def test_feet_on_the_last_row(self):
        for cell in ((10, 20), (8, 17), (19, 41), (6, 9)):
            for size in aw.SIZES:
                for hat in ("", "crown"):
                    c = self.canvas(cell); lines, g = self.draw(c, agent("n", "checking"), look=aw.Look(hat=hat), clawd_size=size)
                    (row, _, _, _, _, y), = self.placed(g); high = int(re.search(r"a=t,.*?v=(\d+)", g)[1])
                    n = {"small": 2, "large": 3}[size] + bool(hat)
                    bottom = (row - 1) * cell[1] + y + high; self.assertEqual(bottom % cell[1], 0)
                    self.assertLess(y, cell[1]); self.assertLessEqual(high, (n + 1) * cell[1])  # at most into the blank line above
    def test_walks_by_the_pixel(self):
        c = self.canvas(); xs = []
        for i in range(0, 450):
            (_, col, _, _, x, _), = self.placed(self.draw(c, agent("n", "reading"), i / 3, 80, aw.Look())[1]); self.assertLess(x, 10); xs.append(col * 10 + x)
        self.assertLessEqual(max(abs(a - b) for a, b in zip(xs, xs[1:])), 2); self.assertAlmostEqual(max(xs) - min(xs), 240, delta=3)
    def test_uploads_once_and_cleans_up(self):
        c = self.canvas(); a = agent("n", "working"); total = 0
        for i in range(900):
            with mock.patch.object(aw, "moment", lambda *_: ""): _, g = self.draw(c, a, i / 3, look=aw.Look()); total += g.count("a=t,"); self.assertEqual(len(c.live), 1)
        self.assertLessEqual(total, 2 * aw.LOOP); self.assertEqual(total, len(c.known))
        _, g = c.flush(["nothing"], 99); self.assertEqual(c.live, set()); self.assertIn("a=d,d=i", g)
        n = len(c.known); c.forget(); self.assertEqual(c.known, {}); self.assertEqual(c.flush([], 9)[1].count("a=d,d=I"), n)
    def test_two_agents_alike(self):
        c = self.canvas(); o = self.opts(c)
        with mock.patch.object(aw, "look", lambda *_: aw.Look()): lines = [l for i in "ab" for l in aw.card(agent(i, "checking"), 60, time.time(), 0, o)]
        got = self.placed(c.flush(lines, 99)[1]); self.assertEqual(len({p[2] for p in got}), 1); self.assertEqual(len({p[3] for p in got}), 2)
    def test_not_below_the_pane(self): self.assertEqual(self.placed(self.draw(self.canvas(), agent("n"), height=6)[1]), [])
    def test_every_look_is_different(self):
        art = lambda tier=None, k=0, mode="checking", **l: repr(sorted(aw.pixel_art(aw.Look(**l), tier, k, mode, (1, 2, 3), (4, 5, 6)).items()))
        for what, values in (("species", aw.SPECIES), ("eyes", range(4)), ("arms", range(3)), ("legs", range(3)), ("hat", ["", *aw.HATS]), ("glasses", ["", *aw.GLASSES])):
            self.assertEqual(len({art(**{what: v}) for v in values}), len(values), what)
        self.assertEqual(len({art(tier=t) for t in (None, *aw.TIERS)}), 4)
        self.assertEqual(len({art(mode=m) for m in TOOLS}), len(TOOLS))  # every activity is its own scene
        for m in TOOLS: self.assertGreaterEqual(len({art(k=k, mode=m) for k in range(aw.LOOP)}), 4, m)
        waits = [art(k=k) for k in range(aw.LOOP)]  # on the spot, but never frozen: he breathes, taps a foot and blinks
        self.assertGreaterEqual(len(set(waits)), 4); self.assertTrue(all(len(set(waits[k:k + 13])) > 1 for k in range(aw.LOOP - 13)))
    def test_scenes_fit(self):
        for m in TOOLS:
            for sp in aw.SPECIES:
                for hat in ("", *aw.HATS):
                    for tier in (None, *aw.TIERS):
                        for k in range(0, aw.LOOP, 5):
                            art = aw.pixel_art(aw.Look(sp, hat=hat), tier, k, m, (1, 2, 3), (4, 5, 6))
                            for (x, y), c in art.items():
                                self.assertTrue(0 <= x < aw.art_width(m) and aw.ART_TOP <= y < aw.ART_H, (m, x, y)); self.assertTrue(len(c) == 4 and all(0 <= v <= 255 for v in c), c)
        for m in ("reading", "starting"): self.assertEqual(aw.art_width(m), aw.ART_W)  # he turns around on the spot
    def test_treadmill(self):
        art = lambda k, tier=None: aw.pixel_art(aw.Look(), tier, k, "running tests", (1, 2, 3), (4, 5, 6)); floor = lambda a, y: [a.get((x, y)) for x in range(2, 26)]
        self.assertNotIn(None, floor(art(0), 20)); self.assertNotEqual(floor(art(0), 20), floor(art(1), 20)); self.assertEqual(floor(art(0), 20), floor(art(0, "ghost"), 20))
        for t in range(0, 60, 7): self.assertEqual({p[1] for p in self.placed(self.draw(self.canvas(), agent("n", "running tests"), t, look=aw.Look())[1])}, {4})
    def test_colours_and_no_accessories(self):
        c = self.canvas(); seen = []
        with mock.patch.object(aw, "pixel_art", lambda *a: seen.append(a) or {}):
            self.draw(c, agent("n"), look=aw.Look(hat="cap", glasses="round"), clawd_color=(9, 8, 7), accessories=False); self.draw(c, agent("n"), clawd_color=None)
        acc = aw.TYPE_COLOURS["backend-developer"][0]
        self.assertEqual((seen[0][0].hat, seen[0][0].glasses, seen[0][4]), ("", "", (9, 8, 7))); self.assertEqual(seen[1][4:6], (acc, acc))
    def test_without_images_it_is_text(self):
        with mock.patch.object(aw, "look", lambda *_: aw.Look()):
            n = time.time(); a = agent("n"); self.assertEqual(aw.card(a, 60, n, 5, aw.Options(clawd_style="pixel")), aw.card(a, 60, n, 5, aw.Options()))
    def test_asks_the_terminal(self):
        for answer, want in ((b"\x1b_Gi=31;OK\x1b\\\x1b[?62;c", True), (b"\x1b[?1;2c", False)):
            r, w = os.pipe(); os.write(w, answer)
            with contextlib.redirect_stdout(io.StringIO()): self.assertIs(aw.draws_images(r), want)
            os.close(r); os.close(w)

class PixelSwitch(Isolated):
    def test_config_and_flag(self):
        self.assertEqual(self.run_main().clawd_style, "text")
        self.write("global", 'clawd_style = "pixel"\n'); self.assertEqual(self.run_main().clawd_style, "pixel"); self.assertEqual(self.run_main("--clawd-style", "text").clawd_style, "text")
        self.write("project", 'clawd_style = "oil"\n'); self.assertEqual(self.run_main().clawd_style, "pixel"); self.assertIn("clawd_style", self.err)
        self.assertEqual(Split("test_split").child("--clawd-style", "pixel"), ["--clawd-style", "pixel"]); self.assertIn("clawd_style", aw.__doc__); self.assertIn("--clawd-style", aw.__doc__)

class Reactions(unittest.TestCase):
    """Pixel style only: he reacts to test results, waves when he is done and sleeps when idle."""
    ACTS = ("cheering", "falling", "waving", "sleeping")
    def setUp(self): self.c = aw.Sprites(); self.c.cell = (10, 20); self.now = time.time()
    def opts(self, **o): return aw.Options(**{"clawd_style": "pixel", "sprites": self.c, "rare_rate": 0, **o})
    def result(self, a, text, ago=0):
        a.consume({"type": "user", "timestamp": datetime.fromtimestamp(self.now - ago, timezone.utc).isoformat(), "message": {"content": [{"type": "tool_result", "content": text}]}}); return a
    def frame(self, agents, at=0, **o):
        with mock.patch.object(aw.time, "time", lambda: self.now + at): return self.c.flush(aw.frame(agents, 80, 999, 0, False, self.opts(**o)), 999)
    def test_verdict(self):
        for text, want in (("== 3 passed in 0.1s ==", True), ("== 1 failed, 2 passed in 0.1s ==", False), ("== 1 error in 0.1s ==", False), ("== 2 skipped in 0.1s ==", None), ("hello", None),
                           ("Passed! - Failed: 0, Passed: 3, Skipped: 0", True), ("Tests  1 failed | 2 passed", False), ("Tests  2 passed", True)):
            a = self.result(agent("n", "running tests"), text); self.assertEqual(a.verdict and a.verdict[1], want, text)
        a = self.result(agent("n"), "== 3 passed in 0.1s =="); v = a.verdict; self.assertAlmostEqual(v[0], self.now, places=2); self.result(a, "ls"); self.assertEqual(a.verdict, v)
    def test_reaction_plays_once(self):
        for text, name in (("== 3 passed in 0.1s ==", "cheering"), ("== 1 failed in 0.1s ==", "falling")):
            a = self.result(agent(name, "running tests"), text)
            self.assertEqual(self.c.act(a, self.now + 1), (name, 0)); self.assertEqual(self.c.act(a, self.now + 3.01), (name, 24))
            self.assertIsNone(self.c.act(a, self.now + 5.1)); self.assertIsNone(self.c.act(a, self.now + 9))
            self.result(a, text, ago=-20); self.assertEqual(self.c.act(a, self.now + 21), (name, 0))  # the next run counts again
    def test_old_news(self):
        self.assertIsNone(self.c.act(self.result(agent("n"), "== 3 passed in 0.1s ==", ago=60), self.now))
        self.assertIsNone(self.c.act(agent("n", handback=True, age=60), self.now)); self.assertIsNone(self.c.act(agent("m"), self.now))
    def test_waves_then_leaves(self):
        a, other = agent("finisher", handback=True), agent("runner")
        for at, there in ((0, True), (3.9, True), (4.1, False), (60, False)):
            lines, g = self.frame([a, other], at); self.assertEqual("finisher" in strip("\n".join(lines)), there, at); self.assertEqual(g.count("a=p,"), 1 + there)
        self.assertNotIn("finisher", strip("\n".join(self.frame([agent("finisher2", handback=True, age=99)])[0])))
        lines, g = self.frame([a], 60, show_all=True); self.assertIn("finisher", strip("\n".join(lines))); self.assertEqual(g.count("a=p,"), 0)
        b = agent("ended", end=True, age=6); self.assertIn("ended", strip("\n".join(self.frame([b])[0])))
    def test_place_in_the_list_while_waving(self):
        a, b = agent("late", handback=True, age=1), agent("early", age=30); t = strip("\n".join(self.frame([b, a])[0])); self.assertLess(t.index("late"), t.index("early"))
    def test_sleeps(self):
        a = agent("sleeper", age=700); self.assertEqual(self.c.act(a, self.now), ("sleeping", None))
        self.assertNotIn("sleeper", strip("\n".join(self.frame([a])[0]))); self.assertEqual(self.frame([a], show_all=True)[1].count("a=p,"), 1)
    def test_text_style_and_no_clawd(self):
        mine = [agent("sleeper", age=700), agent("finisher", handback=True), self.result(agent("runner"), "== 3 passed in 0.1s ==")]
        for all_ in (True, False):
            with mock.patch.object(aw.time, "time", lambda: self.now):
                text = aw.frame(mine, 80, 999, 0, False, aw.Options(show_all=all_, rare_rate=0)); self.assertEqual("finisher" in strip("\n".join(text)), all_)
                self.assertEqual("finisher" in strip("\n".join(aw.frame(mine, 80, 999, 0, False, self.opts(show_all=all_, clawd=False)))), all_)
            self.assertEqual(self.frame(mine, show_all=all_, clawd=False)[1].count("a=p,"), 0)
    def test_art(self):
        art = lambda m, k, lk=aw.Look(), tier=None: aw.pixel_art(lk, tier, k, m, (1, 2, 3), (4, 5, 6))
        for m in self.ACTS:
            self.assertGreaterEqual(len({repr(sorted(art(m, k).items())) for k in range(aw.LOOP)}), 8, m)
            for sp in aw.SPECIES:
                for i, hat in enumerate(("", *aw.HATS)):
                    for tier in (None, *aw.TIERS):
                        for k in range(i, aw.LOOP, 6):
                            for (x, y), c in art(m, k, aw.Look(sp, hat=hat, glasses=["", *aw.GLASSES][i % 4]), tier).items():
                                self.assertTrue(0 <= x < aw.art_width(m) and aw.ART_TOP <= y < aw.ART_H, (m, x, y)); self.assertTrue(len(c) == 4 and all(0 <= v <= 255 for v in c), (m, c))
        his = lambda m, k: sum(c[:3] == (1, 2, 3) for c in art(m, k).values())
        self.assertGreater(his("waving", 5), 50); self.assertEqual(his("waving", aw.LOOP - 1), 0)  # gone
        self.assertEqual(his("falling", 26), 0); self.assertGreater(his("falling", aw.LOOP - 1), 50)  # off the treadmill, and back

class Activities(unittest.TestCase):
    """The pixel style tells apart what the text style calls working, reading or checking."""
    def scene(self, name, **inp):
        a = agent("n"); a.last_tool = (name, inp); return a.scene()
    def test_commands(self):
        for want, commands in {
            "searching code": ("grep -rn foo src", "cd /a/b && rg foo | head -5", "find . -name '*.py' | xargs cat", "x=1; grep a b | sort"),
            "reading": ("cat a.txt", "sed -n '1,20p' a.py", "cd x && head -5 a | grep b", "ls -la; wc -l x", "cat a <<< grep"),
            "git": ("git status --short", "cd x && git -C y diff | head", "gh pr view 3", "git log | grep fix"),
            "building": ("npm run build", "npm ci && npm run lint", "dotnet build -c Release 2>&1 | tail -5", "pip install x", "uv pip install x", "docker compose build", "make", "go build ./...", "npx vite build"),
            "waiting": ("sleep 60; cat log", "until grep -q x log; do sleep 5; done", "tail -f log", "wait"),
            "checking": ("npm run lint", "npx tsc --noEmit", "ruff check . | grep x"),
            "working": ("python3 x.py | head", "echo grep", "sed -i s/a/b/ x", "cat > x.sh <<'EOF'\ngit status\ngrep a\nEOF", "python3 - <<E\nfind\nE\necho hi", "node a.js 2>&1 | tail -20", "", "makeup", "echo 'a; git b'"),
            "running tests": ("npm test", "dotnet test | grep Failed", "sleep 1; pytest"),
        }.items():
            for c in commands: self.assertEqual(self.scene("Bash", command=c), want, c)
        self.assertEqual(self.scene("Bash", command="cat x.sh <<EOF | wc\ngit\nEOF\n"), "reading")
    def test_tools(self):
        for name, want in (("WebFetch", "searching the web"), ("WebSearch", "searching the web"), ("Grep", "searching code"), ("Glob", "searching code"), ("Agent", "waiting"), ("Read", "reading"), ("Skill", "working")):
            self.assertEqual(self.scene(name), want)
        self.assertEqual(aw.Agent("/x/agent-n.jsonl").scene(), "starting"); self.assertEqual(self.scene("Edit", file_path="/a/FooTests.cs"), "writing tests")
    def test_long_commands_are_quick(self):
        t = time.time()
        for c in ("grep a | " * 5000, "cat <<A\n" * 5000, "x <<EOF\n" + "git\n" * 50000, "sed " + "a " * 20000, "mvn " + "a " * 5000): self.scene("Bash", command=c)
        self.assertLess(time.time() - t, 3)
    def test_only_the_pixel_style(self):
        a = agent("n"); a.last_tool = ("Bash", {"command": "git status"}); c = aw.Sprites(); c.cell = (10, 20); n = time.time()
        text = lambda o: strip("\n".join(aw.card(a, 60, n, 0, aw.Options(**o))))
        self.assertIn("  git", text({"sprites": c})); self.assertIn("  working", text({})); self.assertIn("  working", text({"sprites": c, "clawd": False}))

NEW = ("plumbing", "searching the web", "searching code", "git", "building", "waiting")
class Life(Reactions):
    """New scenes, reactions and moods. Pixel style only."""
    test_verdict = test_reaction_plays_once = test_old_news = test_waves_then_leaves = test_place_in_the_list_while_waving = None
    test_sleeps = test_text_style_and_no_clawd = None
    MORE = ("ticking", "dropping in", "hatching", "greeting", "casting", "appearing")
    def art(self, m, k, look=aw.Look(), tier=None, mood=""): return aw.pixel_art(look, tier, k, m, (1, 2, 3), (4, 5, 6), mood)
    def test_art(self):
        frames = lambda m, mood="": [repr(sorted(self.art(m, k, mood=mood).items())) for k in range(aw.LOOP)]
        everything = {m: frames(m) for m in (*NEW, *self.MORE)}
        for m in NEW: self.assertGreaterEqual(len(set(everything[m])), 8, m); self.assertTrue(all(len(set(everything[m][k:k + 13])) > 1 for k in range(aw.LOOP - 13)), m)
        self.assertEqual(len({f[20] for f in everything.values()}), len(everything))
        for mood in ("tired", *aw.MOMENTS): self.assertNotEqual(frames("working", mood), frames("working"), mood)
        for f in (self.art("dropping in", 0), self.art("git", 0)): self.assertGreater(len(f), 10)
        self.assertGreater(len(self.art("appearing", 0)), 2); self.assertFalse(any(self.art("appearing", k).get((12, 15)) == (1, 2, 3, 255) for k in range(30))); self.assertEqual(self.art("appearing", 47)[12, 15], (1, 2, 3, 255))  # never an empty picture
    def test_fits(self):
        hats = ("", *aw.HATS, "santa", "witch")
        cases = [(m, "") for m in (*NEW, *self.MORE)] + [(m, mood) for m in (*TOOLS, *NEW) for mood in ("tired", *aw.MOMENTS)]
        for n, (m, mood) in enumerate(cases):
            for i, sp in enumerate(aw.SPECIES):
                for j, hat in enumerate(hats):
                    tier = (None, *aw.TIERS)[(i + j) % 4]
                    for k in range((n + i + j) % 7, aw.LOOP, 7):
                        for (x, y), c in self.art(m, k, aw.Look(sp, hat=hat, glasses=["", *aw.GLASSES][j % 4]), tier, mood).items():
                            if not (0 <= x < aw.art_width(m) and aw.ART_TOP <= y < aw.ART_H and len(c) == 4 and all(0 <= v <= 255 for v in c)): self.fail((m, mood, sp, hat, k, x, y, c))
    def young(self, name, age=1):
        a = agent(name); a.started = self.now - age; return a
    def test_arrives(self):
        names = {self.c.act(self.young(f"a{i}"), self.now)[0] for i in range(20)}; self.assertEqual(names, {"dropping in", "hatching"})
        a = self.young("n"); what = self.c.act(a, self.now); self.assertEqual(what[1], 0); self.assertEqual(self.c.act(a, self.now + 2), (what[0], 24))
        self.assertIsNone(self.c.act(a, self.now + 4.1)); self.assertIsNone(self.c.act(self.young("old", 20), self.now))
    def todos(self, a, *states, ago=0):
        a.consume({"type": "assistant", "timestamp": datetime.fromtimestamp(self.now - ago, timezone.utc).isoformat(),
                   "message": {"content": [{"type": "tool_use", "name": "TodoWrite", "input": {"todos": [{"content": "x", "status": s} for s in states]}}]}}); return a
    def test_ticks(self):
        a = self.todos(agent("n"), "completed", "pending"); self.assertIsNone(a.ticked)  # nothing to compare with
        self.todos(a, "completed", "in_progress"); self.assertIsNone(a.ticked)
        self.todos(a, "completed", "completed"); self.assertAlmostEqual(a.ticked, self.now, places=2); self.assertEqual(self.c.act(a, self.now), ("ticking", 0))
        self.todos(a); self.assertIsNone(self.c.act(a, self.now + 5))
    def test_one_after_the_other(self):
        a = self.result(agent("n", "running tests"), "== 3 passed in 0.1s ==", ago=1); self.assertEqual(self.c.act(a, self.now), ("cheering", 0))
        self.todos(a, "pending"); self.todos(a, "completed"); self.assertEqual(self.c.act(a, self.now + 1), ("cheering", 12))
        self.assertEqual(self.c.act(a, self.now + 4.1), ("ticking", 0)); self.assertIsNone(self.c.act(a, self.now + 9))
        b = self.young("b"); self.c.act(b, self.now); b.done = True; self.assertEqual(self.c.act(b, self.now + 1), ("waving", 0))  # done wins
    def test_neighbour_waves_back(self):
        gone, near, far = agent("gone", handback=True), agent("near", age=2), agent("far", age=3); shown = [gone, near, far]
        act = lambda a, at: (self.c.meet(shown, self.now + at), self.c.act(a, self.now + at))[1]
        self.assertEqual(act(near, 0), ("greeting", 0)); self.assertEqual(act(near, 1), ("greeting", 12)); self.assertIsNone(act(far, 1)); self.assertIsNone(act(near, 2.1))
        self.c = aw.Sprites(); self.c.cell = (10, 20); self.result(near, "== 3 passed in 0.1s =="); self.assertEqual(act(near, 0)[0], "cheering"); self.assertIsNone(act(far, 0))
        self.c.meet([near], self.now); self.assertIsNone(self.c.greeter)
        self.assertEqual(self.frame([agent("gone2", handback=True), far], 0)[1].count("a=p,"), 2); self.assertEqual(self.c.greeter[0], "far")
    def drawn(self, a, clock=0, now=None, **look):
        """The look, art frame, scene and mood that clawd() asks for."""
        seen = []; self.c.clock = clock; self.c.forget()
        with mock.patch.object(aw, "pixel_art", lambda *p: seen.append(p) or {}), mock.patch.object(aw, "look", lambda *_: aw.Look(**look)): aw.clawd(a, 60, int(clock), (1, 2, 3), self.opts(**({"accessories": False} if look.get("legs") else {})), None, now or self.now)
        (his, _, k, mode, _, _, mood), = seen; return his, k, mode, mood
    def test_moments(self):
        got = [aw.moment(i, n) for i in ("a", "b", "c") for n in range(4000)]
        for m in aw.MOMENTS: self.assertAlmostEqual(got.count(m) / len(got), 1 / 72, delta=.004)
        n = next(n for n in range(999) if aw.moment("n", n)); a = agent("n", "working")
        got = self.drawn(a, (n * aw.LOOP + 5) / 1.5 + .01); self.assertEqual((got[1], got[3]), (5, aw.moment("n", n)))
    def test_two_jobs(self):
        a = agent("n", "working"); jobs = [self.drawn(a, (n * aw.LOOP + 5) / 1.5 + .01)[2] for n in range(12)]
        self.assertEqual({tuple(jobs[i:i + 3]) for i in range(0, 12, 3)}, {("working",) * 3, ("plumbing",) * 3}); self.assertNotEqual(jobs[0], jobs[3]); self.assertEqual(jobs[:6], jobs[6:])
        self.assertEqual(a.scene(), "working")  # the card's label stays
        self.assertGreater(len({self.drawn(agent(f"j{i}", "working"))[2] for i in range(20)}), 1)
    def test_tired(self):
        with mock.patch.object(aw, "moment", lambda *_: ""):
            for age, want in ((3500, ""), (3700, "tired")):
                self.assertEqual(self.drawn(self.young("n", age))[3], want)
            a = self.young("n", 9999); a.started = None; self.assertEqual(self.drawn(a)[3], "")
    def test_long_test_runs(self):
        for phase, age, want in (("running tests", 5, 15), ("running tests", 40, 30), ("checking", 40, 15)):
            self.assertEqual(self.drawn(agent("n", phase, age=age), 10)[1], want)
    def test_hats_of_the_season(self):
        at = lambda *d: datetime(2026, *d, 12).timestamp(); a = agent("n")
        for day, want in (((10, 23), ""), ((10, 24), "witch"), ((10, 31), "witch"), ((11, 1), ""), ((12, 1), "santa"), ((12, 26), "santa"), ((12, 27), ""), ((12, 31), "party"), ((1, 1), "party"), ((1, 2), "")):
            self.assertEqual(aw.season_hat(at(*day)), want, day); self.assertEqual(self.drawn(a, now=at(*day), hat="cap")[0].hat, want or "cap"); self.assertEqual(self.drawn(a, now=at(*day))[0].hat, "")
        self.assertEqual(self.drawn(a, now=at(12, 10), hat="cap", legs=1)[0].hat, "")  # legs: here with accessories off

class MainSession(unittest.TestCase):
    """A card for the session the user talks to, above its subagents."""
    def setUp(self):
        self.tmp = tempfile.mkdtemp(); self.addCleanup(sh.rmtree, self.tmp); self.now = time.time()
        self.dir = os.path.join(self.tmp, "projects", "-p"); self.other = os.path.join(self.tmp, "projects", "-q"); self.files = os.path.join(self.tmp, "sessions")
        for d in (self.dir, self.other, self.files): os.makedirs(d)
        p = mock.patch.multiple(aw, PROJECTS=os.path.dirname(self.dir), SESSIONS=self.files); p.start(); self.addCleanup(p.stop)
    def line(self, type_, content=None, ago=1, **k):
        return {"type": type_, "timestamp": datetime.fromtimestamp(self.now - ago, timezone.utc).isoformat(), "message": {"content": content, **k.pop("message", {})}, **k}
    def human(self, text, ago=60): return self.line("user", text, ago, origin={"kind": "human"})
    def tool(self, name, ago=1, **i): return self.line("assistant", [{"type": "tool_use", "name": name, "input": i}], ago, message={"stop_reason": "tool_use", "model": "claude-opus-5-6"})
    def end(self, ago=1): return self.line("assistant", [{"type": "text", "text": "Done."}], ago, message={"stop_reason": "end_turn"})
    def session(self, *lines, state=None):
        a = aw.Session("/x/projects/-p/abc.jsonl"); a.state = state
        for o in lines: a.consume(o)
        return a
    def frame(self, sessions, agents=(), h=99, w=80, **o): return strip("\n".join(aw.frame(list(agents), w, h, 0, False, aw.Options(rare_rate=0, **o), sessions=sessions)))
    def test_prompts(self):
        for want, o in ((None, self.line("user", "hook", isMeta=True)), (None, self.line("user", "<task-notification>x", origin={"kind": "task-notification"})), (None, self.line("user", "peer", origin={"kind": "peer"})),
                        (None, self.line("user", [{"type": "tool_result", "content": "x"}])), (None, self.line("user", "<command-name>/model</command-name>")), (None, self.line("user", [{"type": "text", "text": "[Request interrupted by user]"}])),
                        (None, self.line("assistant", "x")), (None, self.line("user", None)), ("fix it", self.human("fix it")), ("old", self.line("user", "old")), ("look", self.line("user", [{"type": "image"}, {"type": "text", "text": "look"}])),
                        ("/ship now", self.human("<command-message>ship</command-message>\n<command-name>/ship</command-name>\n<command-args>now</command-args>"))):
            self.assertEqual(aw.asked(o), want, o)
    def test_each_turn_starts_again(self):
        a = self.session(self.human("x")); self.assertEqual(a.title, "abc"); a.cwd = "/p/desk"; self.assertEqual(a.title, "desk")
        a = self.session(self.human("first", 500), self.tool("Read", 400), self.tool("Read", 390), self.line("user", [{"type": "tool_result", "content": "== 3 passed in 0.1s =="}], 385), self.end(380), {"type": "ai-title", "aiTitle": "a-title"}, self.human("second thing", 60), self.line("user", "x", isSidechain=True), self.tool("Bash", 2, command="git status"))
        self.assertEqual((a.id, a.title, a.goal(), a.tools, a.kind, a.scene(), a.meta["model"]), ("abc", "a-title", "second thing", 1, "main session", "git", "claude-opus-5-6")); self.assertAlmostEqual(a.started, self.now - 60, places=2); self.assertEqual((a.tests, a.verdict), ([], None))
        a.consume({"type": "custom-title", "customTitle": "mine"}); a.consume({"type": "ai-title", "aiTitle": "b"}); self.assertEqual(a.title, "mine")
    def test_status(self):
        busy, ended = (self.human("x"), self.tool("WebFetch", 20)), (self.human("x"), self.tool("WebFetch", 20), self.end(10))
        for lines, state, helpers, want in ((busy, "busy", False, ("running", "searching the web")), (ended, "idle", False, ("waiting", aw.WAITING)), (ended, None, False, ("waiting", aw.WAITING)), (busy, None, False, ("running", "searching the web")),
                                            (busy, "waiting", False, ("waiting", aw.WAITING)), (busy, "waiting", True, ("waiting", aw.WAITING)), (ended, "idle", True, ("running", aw.HELPED)), (ended, None, True, ("running", aw.HELPED)), (busy, "idle", False, ("waiting", aw.WAITING))):
            a = self.session(*lines, state=state); a.helpers = helpers; self.assertEqual((a.status(self.now), a.scene()), want, (state, helpers))
        self.assertEqual(self.session(self.human("x", 900), self.tool("Bash", 800, command="make"), state="busy").status(self.now), "running")  # a long command
        self.assertEqual(self.session(self.human("x"), self.line("user", [{"type": "text", "text": "[Request interrupted by user]"}], 9)).status(self.now), "waiting")
    def test_frame(self):
        a = self.session(self.human("please fix"), self.end(10), state="idle"); sub = agent("helper")
        t = self.frame([a], [sub]); self.assertLess(t.index("main session"), t.index("helper")); self.assertIn("please fix", t); self.assertIn(aw.WAITING, t); self.assertIn("1 running · 0 hidden", t)
        sub.path = "/x/projects/-p/abc/subagents/agent-helper.jsonl"; t = self.frame([a], [sub]); self.assertIn(aw.HELPED, t); self.assertNotIn(aw.WAITING, t)
        t = self.frame([a]); self.assertIn("please fix", t); self.assertIn("No agents running", t); self.assertIn(aw.WAITING, t)
        self.assertNotIn("please fix", strip("\n".join(aw.frame([], 80, 99, 0, False, aw.Options(), note="gone", sessions=[a]))))
        for w in (42, 60, 90):
            for state in ("busy", "idle"):
                for size in aw.SIZES:
                    a.state = state; self.assertEqual({aw.vis_len(x) for x in aw.card(a, w, self.now, 9, aw.Options(clawd_size=size))}, {w})
    def test_pixels(self):
        c = aw.Sprites(); c.cell = (10, 20); a = self.session(self.human("x", 5), self.tool("Read", 4), state="busy"); self.assertIsNone(c.act(a, self.now))  # no arrival at every prompt
        a.state = "idle"; self.assertIsNone(c.act(a, self.now)); self.assertEqual(c.act(a, self.now + 700), ("sleeping", None))
        a.started -= 9999; self.assertNotEqual(c.mood(a, self.now, 1)[0], "tired")
        self.assertEqual(self.frame([a], sprites=c).count("\x1b_G"), 1)
        frames = [repr(sorted(aw.pixel_art(aw.Look(), None, k, aw.WAITING, (1, 2, 3), (4, 5, 6)).items())) for k in range(aw.LOOP)]
        self.assertGreater(len(set(frames)), 7); self.assertTrue(all(len(set(frames[k:k + 13])) > 1 for k in range(aw.LOOP - 13)))
        for sp in aw.SPECIES:
            for hat in ("", *aw.HATS, "santa", "witch"):
                for tier in (None, *aw.TIERS):
                    for mood in ("", *aw.MOMENTS):
                        for k in range(0, aw.LOOP, 9):
                            for (x, y), p in aw.pixel_art(aw.Look(sp, hat=hat), tier, k, aw.WAITING, (1, 2, 3), (4, 5, 6), mood).items():
                                if not (0 <= x < aw.SCENE_W and aw.ART_TOP <= y < aw.ART_H and all(0 <= v <= 255 for v in p)): self.fail((sp, hat, x, y, p))
    def test_spell(self):
        c = aw.Sprites(); c.cell = (10, 20); main = self.session(self.human("x"), self.tool("Agent", 1), state="busy"); other = self.session(self.human("y"), state="busy"); other.id = "other"
        def new(name, age, session="abc"): a = agent(name); a.started = self.now - age; a.path = f"/x/projects/-p/{session}/subagents/agent-{name}.jsonl"; return a
        a, old = new("a", 1), new("old", 99); at = lambda t, *who: (c.meet(who, self.now + t), [c.act(x, self.now + t) for x in who])[1]
        self.assertEqual(at(0, main, other, old, a), [("casting", 0), None, None, ("appearing", 0)]); self.assertEqual(at(2, main, other, old, a), [("casting", 24), None, None, ("appearing", 24)])
        b = new("b", -3); self.assertEqual(at(3, main, a, b), [("casting", 0), ("appearing", 36), ("appearing", 0)])  # a second one: he starts again
        self.assertEqual(at(8, main, a, b), [None] * 3)
        self.assertIn(at(0, new("alone", 1))[0][0], ("dropping in", "hatching")); self.assertIn(at(0, main, new("stranger", 1, "zzz"))[1][0], ("dropping in", "hatching"))  # nobody there to cast it
        c.__init__(); c.cell = (10, 20); lines, g = c.flush(aw.frame([new("a", 1)], 80, 99, 0, False, aw.Options(rare_rate=0, clawd_style="pixel", sprites=c), sessions=[main]), 99)
        self.assertEqual(g.count("a=p,"), 2); self.assertEqual(c.casting, {"abc": 0}); self.assertEqual({k[0][3] for k in c.known}, {"casting", "appearing"})
    def put(self, name, folder=None, pid=None, status="busy", start=None):
        path = os.path.join(folder or self.dir, name + ".jsonl")
        with open(path, "w") as f: f.write(json.dumps(self.human(name)) + "\n")
        if pid:
            with open(os.path.join(self.files, f"{name}.json"), "w") as f: json.dump({"pid": pid, "sessionId": name, "status": status, "procStart": start}, f)
        return path
    def found(self, dirs=None, pid=None, into=None):
        into = {} if into is None else into; aw.find_sessions(into, dirs or [self.dir], pid); return {a.id: a.state for a in into.values()}
    def test_finds_the_sessions(self):
        me, parent = os.getpid(), os.getppid()
        self.put("mine", pid=me); self.put("elsewhere", self.other, parent, "idle"); self.put("ended", pid=2 ** 30); self.put("past"); self.put("reused", pid=me, start="1")
        with open(os.path.join(self.files, "bad.json"), "w") as f: f.write("{")
        self.assertEqual(self.found(), {"mine": "busy"}); self.assertEqual(self.found([self.dir, self.other]), {"mine": "busy", "elsewhere": "idle"})
        self.assertEqual(self.found(pid=parent), {"elsewhere": "idle"})  # the followed window's own
        self.put("mine", pid=me, status="new-word"); self.assertEqual(self.found(), {"mine": None})
        kept = {}; self.found(into=kept); os.remove(os.path.join(self.files, "mine.json")); self.assertEqual(self.found(into=kept), {})
    def test_without_session_files(self):
        old, new = self.put("old"), self.put("new"); os.utime(old, (1, self.now - 60)); self.assertEqual(self.found(), {"new": None})
        os.utime(new, (1, 9)); os.utime(old, (1, 8)); self.assertEqual(self.found(), {}); self.assertEqual(self.found([self.other]), {})

class Responsive(MainSession):
    """The pane shows every card at any size: side by side when wide, shorter when low."""
    for _name in [n for n in dir(MainSession) if n.startswith("test_")]: locals()[_name] = None
    del _name
    def cards(self, n): return [self.session(self.human("please fix"), self.tool("Read", 2), state="busy")], [agent(f"job{i}", list(TOOLS)[i % len(TOOLS)], todos=TODOS if i % 2 else None) for i in range(n)]
    def lines(self, w, h, n, big=False, **o):
        s, a = self.cards(n); return [strip(re.sub("\x1b]66;s=2;(.*?)\x07", r"\1\1", x)) for x in aw.frame(a, w, h, 0, big, aw.Options(**o), project="/p/a-long-project-name", sessions=s)]
    def test_fits_every_size(self):
        for w in (24, 30, 41, 46, 60, 80, 109, 111, 200, 320):
            for h in (3, 6, 10, 16, 23, 24, 40, 90):
                for n in (0, 1, 3, 7):
                    for o in ({}, {"clawd": False}, {"clawd_size": "large", "big": True}):
                        ls = self.lines(w, h, n, **o); self.assertLessEqual(len(ls), h); self.assertLessEqual(max(map(len, ls)), w, (w, h, n, o))
                        text = "\n".join(ls); seen = 1 + sum(f"job{i}" in text for i in range(n)); more = re.search(r"… (\d+) more", text)
                        if h > 3: self.assertEqual(seen + int(more[1] if more else 0), n + 1, (w, h, n, o))
                        for l in ls: self.assertEqual(l.count("╭"), l.count("╮")); self.assertEqual(l.count("│") % 2, 0)
    def test_uses_the_room(self):
        self.assertEqual(self.lines(80, 200, 3)[3].count("╭"), 1); self.assertEqual(self.lines(130, 200, 3)[3].count("╭"), 2)
        wide = self.lines(200, 20, 3); self.assertEqual(wide[1].count("╭"), 4); self.assertIn("job0", wide[2]); self.assertIn("please fix", "\n".join(wide))
        self.assertEqual(self.lines(200, 50, 0)[3].count("╭"), 1)  # a single card takes the whole width
        self.assertNotIn("more", "\n".join(self.lines(70, 12, 7))); self.assertIn("4 more", "\n".join(self.lines(70, 6, 7)))
    def test_less_and_less(self):
        sizes = [sum(bool(x.strip("│ ")) for x in map(strip, aw.card(agent("n", todos=TODOS), 60, self.now, 0, aw.Options(), level))) for level in range(5)]
        self.assertEqual(sizes, sorted(sizes, reverse=True)); self.assertEqual(len(set(sizes)), 5); self.assertEqual(sizes[-1], 1)
        for level in range(5):
            for w in (22, 30, 44, 100):
                for a in (agent("a title that is long enough to be cut", "running tests", todos=TODOS), agent("d", handback=True), agent("i", age=700), self.session(self.human("x"), self.end(9))):
                    got = {aw.vis_len(x) for x in aw.card(a, w, self.now, 5, aw.Options(), level)}; self.assertLessEqual(max(got), w); self.assertEqual(len(got) == 1 or level == 4, True, (level, w, got))
    def test_header_drops_what_does_not_fit(self):
        head = lambda w, **k: strip(" / ".join(aw.header(w, [agent("a")], self.now, False, aw.Options(), "/p/project-name", **k)))
        self.assertIn("project-name · 1 running · 0 hidden", head(80)); self.assertNotIn("project", head(34)); self.assertIn("1 running · 0 hidden", head(34)); self.assertIn("q to quit", head(34)); self.assertNotIn("…", head(24)); self.assertIn("1 running", head(24))
        self.assertEqual(len(aw.header(100, [], self.now, True, aw.Options(), None, short=True)), 1)
    def test_images_side_by_side(self):
        c = aw.Sprites(); c.cell = (10, 20); s, a = self.cards(3)
        for w, h, columns in ((200, 24, 4), (70, 40, 1)):
            lines, g = c.flush(aw.frame(a, w, h, 0, False, aw.Options(rare_rate=0, clawd_style="pixel", sprites=c), sessions=s), h)
            at = re.findall(r"\x1b\[(\d+);(\d+)H\x1b_Ga=p", g); self.assertEqual(len(at), 4); self.assertEqual(len({int(x) // (w // columns) for _, x in at}), columns)
        self.assertEqual(c.flush(aw.frame(a, 70, 8, 0, False, aw.Options(clawd_style="pixel", sprites=c), sessions=s), 8)[1].count("a=p,"), 0); self.assertEqual(c.live, set())
    def test_places_stay(self):
        a = [agent(f"job{i}") for i in range(4)]; order = lambda: re.findall(r"job\d", strip("\n".join(aw.frame(a, 80, 999, 0, False, aw.Options()))))
        for i, x in enumerate(a): x.started = self.now - 100 + i
        first = order(); a[2].last_ts = self.now; self.assertEqual(order(), first); self.assertEqual(first, ["job0", "job1", "job2", "job3"])

class MainSwitch(Isolated):
    def test_config_and_flag(self):
        self.assertIs(self.run_main().main, True); self.assertIs(self.run_main("--no-main").main, False)
        self.write("global", "main = false\n"); self.assertIs(self.run_main().main, False); self.assertIs(self.run_main("--main").main, True)
        self.write("project", "main = 3\n"); self.run_main(); self.assertIn("main", self.err); self.assertIn("--no-main", aw.__doc__)
        self.assertEqual(Split("test_split").child("--no-main"), ["--no-main"])

unittest.main()
