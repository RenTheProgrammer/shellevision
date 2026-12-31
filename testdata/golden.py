"""Records what the original Python agent-watch does with made-up transcripts, for golden_test.go.
Usage: python3 testdata/golden.py python/agent-watch testdata/golden.json.gz"""
import base64, gzip, hashlib, importlib.machinery, importlib.util, json, os, random, re, sys, time, zlib
os.environ["TZ"] = "UTC"; time.tzset()
sys.dont_write_bytecode = True
l = importlib.machinery.SourceFileLoader("aw", sys.argv[1]); s = importlib.util.spec_from_loader("aw", l)
aw = importlib.util.module_from_spec(s); sys.modules["aw"] = aw; l.exec_module(aw)
from datetime import datetime, timezone
R = random.Random(7); T0 = 1798000000.25; clock = [T0]
aw.HOME = "/home/u"
aw.time = type("T", (), {"time": staticmethod(lambda: clock[0]), "localtime": time.localtime})
class Clock(datetime):
    @classmethod
    def now(cls, tz=None): return datetime.fromtimestamp(clock[0])
aw.datetime = Clock
iso = lambda t: datetime.fromtimestamp(t, timezone.utc).isoformat(timespec="milliseconds").replace("+00:00", "Z")
sha = lambda b: hashlib.sha256(b).hexdigest()[:20]
line = lambda kind, t, content, **m: json.dumps({"type": kind, "timestamp": iso(t), "cwd": "/home/u/p/desk", "message": {"content": content, **m}}, ensure_ascii=R.random() < .5)
use = lambda t, name, **i: line("assistant", t, [{"type": "text", "text": "ok"}, {"type": "tool_use", "name": name, "input": i}], stop_reason="tool_use", model="claude-opus-5-6")
res = lambda t, text: line("user", t, [{"type": "tool_result", "content": text if R.random() < .5 else [{"type": "text", "text": text}]}])
end = lambda t: line("assistant", t, [{"type": "text", "text": "Done."}], stop_reason="end_turn", model="claude-opus-5-6")

COMMANDS = """grep -rn foo src|cd /a/b && rg foo ¦ head -5|find . -name '*.py' ¦ xargs cat|sed -n '1,20p' a.py|cd x && head -5 a ¦ grep b|ls -la; wc -l x|cat a <<< grep
git status --short|cd x && git -C y diff ¦ head|gh pr view 3|npm run build|npm ci && npm run lint|dotnet build -c Release 2>&1 ¦ tail -5|pip install x|uv pip install x|docker compose build|make|make test|make -j4 all
go build ./...|go -C x test ./...|npx vite build|sleep 60; cat log|until grep -q x log; do sleep 5; done|tail -f log|tail -n 5 -F log|wait|npm run lint|npx tsc --noEmit|ruff check . ¦ grep x|python3 x.py ¦ head|echo grep|sed -i s/a/b/ x
sed --in-place s/a/b/ x|node a.js 2>&1 ¦ tail -20|makeup|echo 'a; git b'|npm test|dotnet test ¦ grep Failed|sleep 1; pytest|pytest -q|python -m pytest tests|python3.12 -m pytest|uv run pytest|poetry run pytest -x|FOO=1 BAR=2 pytest
sudo -E timeout -k 5 30 cargo test|cargo +nightly test --lib|npx jest|pnpm exec vitest run|yarn --cwd app test|npm run test:unit|bundle exec rspec|docker compose exec -T web pytest|docker run -it x go test ./...|./gradlew :app:test|gradle build -x test
mvn -q verify|mvn package -DskipTests|mvn -Dmaven.test.skip install|./mvnw clean install|sh -c 'pytest -q'|bash -lc "npm test && echo ok"|echo pytest|grep pytest x|cat test.py|go vet ./...|cargo clippy|mix test|phpunit|php vendor/bin/phpunit
(cd a; pytest)|{ pytest; }|time -p pytest|git commit -m "fix; pytest"|echo "a ¦ b" ¦ grep a|if grep x y; then git push; fi|while ! curl x; do sleep 1; done|composer install|next build|just check||  |bunx vitest|nice cat x|xvfb-run -a npx jest|brew install go|vim x""".replace("\n", "|").split("|")
COMMANDS = [c.replace("¦", "|") for c in COMMANDS] + ["cat > x.sh <<'EOF'\ngit status\ngrep a\nEOF", "python3 - <<E\nfind\nE\necho hi", "cat x.sh <<EOF | wc\ngit\nEOF\n", "cat <<-'X' | git apply\n\tmake\n\tX\nls",
    "a <<EOF\nnever ends\ngit", "x <<A <<B\ngit\nA\nmake\nB\nrg x", "echo \"multi\nline; git x\" && rg y", "git log --format='%h | %s' | head", "ls\ngit x", "grep 'ü|é' x | wc", "pytest\n", "mvn a\ntest"]
DESCRIPTIONS = ["", "", "", "Run the dotnet test suite", "Typecheck the app", "Look around"]
RESULTS = ["== 3 passed in 0.1s ==", "== 1 failed, 2 passed, 1 warning in 12.34s ==", "2 passed in 1s\n5 failed, 1 error in 3.0s", "== 2 skipped in 0.1s ==", "no tests ran in 0.01s", "Tests:       1 failed, 1 skipped, 4 passed, 6 total\nTime: 3 s",
    "ok  \tx/y\t0.01s\nFAIL\tx/z\t0.2s\n?   \tx/q\t[no test files]", "ok  \tx/y\t(cached)", "FAIL\tx/y [build failed]", "test result: ok. 5 passed; 0 failed; 1 ignored; 0 measured\ntest result: FAILED. 2 passed; 3 failed; 0 ignored",
    "Tests run: 3, Failures: 1, Errors: 0, Skipped: 1, Time elapsed: 0.1 s\nTests run: 4, Failures: 0, Errors: 1, Skipped: 0, Time elapsed: 0.1 s", "Tests run: 3, Failures: 0, Errors: 0, Skipped: 0, Time elapsed: 1 s\n[INFO] Tests run: 3, Failures: 0, Errors: 0, Skipped: 0",
    "Passed!  - Failed:     0, Passed:    12, Skipped:     1, Total: 13", " Tests  2 failed | 40 passed (42)", "\x1b[32m Tests \x1b[39m 7 passed (7)", "nothing here", "took 3 passed in time", "lint ok\n1 passed in 2.00s"]
TODOS = [[("completed", "Read the code"), ("in_progress", "Fix `the` thing that is really quite long and goes on and on past the edge"), *[("pending", f"Step {i} – más ünïcode ✓") for i in range(n)]] for n in (0, 1, 3, 6)]
todos = lambda n, done=0: [{"content": c, "status": "completed" if i < done else s, "activeForm": "Fixing it" if s == "in_progress" else ""} for i, (s, c) in enumerate(TODOS[n])]
TOOLS = [lambda t: use(t, "Read", file_path="/home/u/p/desk/src/deep/a.cs"), lambda t: use(t, "Edit", file_path="/home/u/x/.claude/worktrees/w1/src/a/b/c.ts"), lambda t: use(t, "Write", file_path="/a/FooTests.cs"),
    lambda t: use(t, "Bash", command="dotnet test", description="Run the complete test suite of the whole solution please"), lambda t: use(t, "Bash", command="npm run lint"), lambda t: use(t, "Skill", skill="x"), lambda t: use(t, "Grep", pattern="a.*b"),
    lambda t: use(t, "Glob", pattern="**/*.go"), lambda t: use(t, "WebFetch", url="x"), lambda t: use(t, "Agent", prompt="x"), lambda t: use(t, "mcp__x__y"), *[lambda t, c=c: use(t, "Bash", command=c) for c in ("git status", "grep x y", "npm run build", "sleep 5", "cat a", "python3 x.py", "pytest -q")]]
KINDS = ["Explore", "Plan", "general-purpose", "backend-developer", "frontend-developer", "web-fetch", "agent", "x", None]

def subagent(i, t, session="s1", state=None):
    """Lines of one subagent up to time t."""
    state = state or R.choice(["work", "work", "work", "new", "done", "ended", "idle", "tests", "todo", "old"])
    age = {"new": R.choice([0, 1, 3]), "old": 5000, "idle": 1500}.get(state, R.choice([20, 90, 754, 3700])); quiet = {"idle": 700, "ended": 7}.get(state, R.choice([0, 1, 2]))
    start, last = t - age, t - min(quiet, age); goal = R.choice(["x\n## Goal\nDo *something* quite long and `useful` " * 1 + "again and again " * R.randrange(9), "\n\n  Just_do it\nnow", "## Goal\n\n\nÜber die Brücke gehen"])
    lines = [line("user", start, goal)]
    if state == "todo": lines += [use(last - .5, "TodoWrite", todos=todos(3)), use(last, "TodoWrite", todos=todos(3, 2))]
    elif R.random() < .3: lines.append(use(last, "TodoWrite", todos=todos(R.randrange(4))))
    if state != "new" or R.random() < .5: lines.append(R.choice(TOOLS)(last))
    if state == "tests" or R.random() < .2: lines.append(res(last, R.choice(RESULTS)))
    if state == "ended": lines.append(end(last))
    if state == "done": lines.append(use(last, "SubagentHandback"))
    kind = R.choice(KINDS); meta = {"agentType": kind, "description": R.choice(["api tests", "a title that is really far too long for the card, much too long", "Überprüfung"]), "model": R.choice(["claude-opus-4-5", "", "claude-haiku-5-5"])}
    return {"path": f"/home/u/.claude/projects/-p/{session}/subagents/agent-a{i:x}{R.randrange(16**6):06x}.jsonl", "main": False, "state": "", "meta": {k: v for k, v in meta.items() if v is not None}, "lines": lines}

def session(i, t):
    prompt = {"type": "user", "timestamp": iso(t - R.choice([3, 100, 4000])), "cwd": "/home/u/p/desk", "origin": {"kind": "human"}, "message": {"content": R.choice(["please fix the thing", "<command-message>ship</command-message>\n<command-name>/ship</command-name>\n<command-args>now</command-args>"])}}
    lines = [json.dumps({"type": "user", "timestamp": iso(t - 9000), "message": {"content": "first"}}), use(t - 8000, "Read", file_path="x"), json.dumps(prompt), json.dumps({"type": "user", "isMeta": True, "message": {"content": "hook"}}), R.choice(TOOLS)(t - 2)]
    if R.random() < .5: lines.append(json.dumps({"type": "ai-title", "aiTitle": "a-session-title"}))
    if R.random() < .2: lines.append(json.dumps({"type": "custom-title", "customTitle": "Mine"}))
    if R.random() < .4: lines.append(end(t - R.choice([1, 8, 700])))
    elif R.random() < .3: lines.append(line("user", t - 1, [{"type": "text", "text": "[Request interrupted by user]"}]))
    return {"path": f"/home/u/.claude/projects/-p/s{i}.jsonl", "main": True, "state": R.choice(["busy", "busy", "idle", "", "waiting"]), "meta": {}, "lines": lines}

def make(a):
    x = aw.Session(a["path"]) if a["main"] else aw.Agent(a["path"])
    if a["main"]: x.state = a["state"] or None
    else: x.meta = dict(a["meta"])
    for o in a["lines"]: x.consume(json.loads(o))
    return x

def plain_graphics(g):
    """Images as a hash of their pixels, because every zlib packs them differently."""
    out, data = [], None
    for part in re.findall(r"\x1b_G[^\x1b]*\x1b\\|\x1b\[\d+;\d+H", g):
        m = re.fullmatch(r"\x1b_G(a=t,.*?)?q=2,m=([01]);(.*)\x1b\\", part)
        if not m: out.append(part); continue
        if m[1]: about, data = m[1], ""
        data += m[3]
        if m[2] == "0": out.append(about + sha(zlib.decompress(base64.b64decode(data))))
    return "\n".join(out)

def frames():
    cases = []
    for n in range(260):
        pixel = n % 2 == 0; t = T0 + R.choice([0, 0, 3 * 86400, 8 * 86400, 9 * 86400]) + n
        agents = [subagent(i, t, R.choice(["s0", "s0", "zz"])) for i in range(R.choice([0, 1, 2, 3, 5, 9]))]; mains = [session(i, t) for i in range(R.choice([0, 1, 1, 2]))]
        o = {"show_all": R.random() < .5, "clawd": R.random() < .9, "clawd_size": R.choice(["small", "large"]), "accessories": R.random() < .85, "rare_rate": R.choice([0, .04, 1]),
             "force_rare": R.choice([None, None, None, *aw.TIERS]), "clawd_color": R.choice([[217, 119, 87], [1, 2, 3], None]), "extra_tests": R.choice([[], ["python3 x"]]), "hours": R.choice([3, 1.5, 24]), "once": R.random() < .2}
        types = R.choice([{}, {"Explore": {"label": "scout", "colors": [[1, 2, 3], [200, 100, 50]]}, "Plan": {"label": "p"}}])
        cell = R.choice([[10, 20], [8, 17], [19, 41]]); note = "The window is gone, and this is a long note about it." if R.random() < .05 else ""
        sprites = None
        if pixel: sprites = aw.Sprites(); sprites.cell = tuple(cell)
        opts = aw.Options(**{**o, "clawd_color": o["clawd_color"] and tuple(o["clawd_color"]), "extra_tests": tuple(o["extra_tests"])}, types={k: {**v, **({"colors": tuple(map(tuple, v["colors"]))} if "colors" in v else {})} for k, v in types.items()}, sprites=sprites)
        live, top = [make(a) for a in agents], [make(a) for a in mains]; steps = []; tick = R.randrange(3000); project = R.choice(["/home/u/p/desk", "/p/a-very-long-project-name", None]); big = R.random() < .4
        for _ in range(R.choice([3, 5, 9]) if pixel else 3):
            tick += R.choice([1, 1, 7, 30]); clock[0] = t; w, h = R.choice([24, 41, 46, 60, 80, 111, 160, 200]), R.choice([6, 14, 23, 30, 60, 999])
            part = R.choice([0, 1 / 3, 2 / 3])
            if sprites: sprites.clock = tick + part
            lines, g = aw.frame(live, w, h, tick, big, opts, project=project, note=note or None, sessions=top), ""
            if sprites: lines, g = sprites.flush(lines, h)
            steps.append({"now": t, "tick": tick, "part": part, "w": w, "h": h, "lines": "\n".join(lines), "graphics": plain_graphics(g)}); t += R.choice([.12, .5, 1.3, 2.2])
        cases.append({"agents": agents, "sessions": mains, "opts": {**o, "types": types}, "cell": cell if pixel else None, "note": note, "project": project or "", "big": big, "steps": steps})
    return cases

def art():
    out = []; modes = ["running tests", "writing code", "writing tests", "checking", "reading", "starting", "working", "plumbing", "searching the web", "searching code", "git", "building", "waiting", aw.WAITING, aw.HELPED,
        "cheering", "falling", "waving", "greeting", "dropping in", "hatching", "casting", "appearing", "ticking", "sleeping"]
    for mode in modes:
        for k in range(aw.LOOP):
            for _ in range(3):
                look = dict(species=R.choice(list(aw.SPECIES)), eyes=R.randrange(4), arms=R.randrange(3), legs=R.randrange(3), hat=R.choice(["", *aw.HATS, "santa", "witch"]), glasses=R.choice(["", *aw.GLASSES]))
                c = dict(look=look, tier=R.choice(["", "", *aw.TIERS]), k=k, mode=mode, body=R.choice(list(aw.CLAWD_COLOURS.values())), accent=[52, 211, 190], mood=R.choice(["", "", "tired", *aw.MOMENTS]), scale=R.choice([1, 2, 3]), mirror=R.random() < .5, top=R.choice([-2, 0, 3]))
                a = aw.pixel_art(aw.Look(**look), c["tier"] or None, k, mode, tuple(c["body"]), tuple(c["accent"]), c["mood"])
                out.append({**c, "want": sha(aw.scaled(a, aw.art_width(mode), c["scale"], c["mirror"], c["top"]))})
    return out

def commands():
    out = []
    for c in COMMANDS:
        for d in DESCRIPTIONS[2:]:
            for extra in ([], ["just check", "^vi"]):
                phase = aw.command_phase(c, d, tuple(extra)); out.append({"command": c, "description": d, "extra": extra, "phase": phase, "scene": aw.command_activity(c, phase) if phase in ("working", "checking") else phase})
    return out

def results():
    out = []
    for r in RESULTS:
        a = make({"path": "/x/agent-a.jsonl", "main": False, "meta": {}, "lines": [line("user", T0, "x"), res(T0 + 1, r)]}); out.append({"text": r, "tests": a.tests[-1] if a.tests else "", "verdict": None if not a.verdict else a.verdict[1]})
    return out

def looks():
    out = []
    for i in range(600):
        kind, id_ = R.choice(KINDS[:-1]), f"a{R.randrange(16**15):x}"; l = aw.look(kind, id_); g = aw.name_gradient(kind)
        out.append({"kind": kind, "id": id_, "look": [l.species, l.eyes, l.arms, l.legs, l.extra, l.hat, l.glasses], "rare": aw.rarity(id_, .3) or "", "moments": [aw.moment(id_, n) for n in range(60)], "gradient": g})
    return out

def seasons(): return [{"at": T0 + d * 86400 / 2, "hat": aw.season_hat(T0 + d * 86400 / 2)} for d in range(740)]

data = {f.__name__: f() for f in (commands, results, looks, seasons, art, frames)}
with open(sys.argv[2], "wb") as f: f.write(gzip.compress(json.dumps(data, ensure_ascii=False).encode(), 9, mtime=0))
print({k: len(v) for k, v in data.items()}, os.path.getsize(sys.argv[2]) // 1024, "KB")
