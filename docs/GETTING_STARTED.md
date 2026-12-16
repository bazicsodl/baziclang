# Learn Bazic-Lang in 10 Minutes

**Bazic-Lang** is a statically typed, natively compiled programming language (LLVM backend) with built-in full-stack web (`std/webapp.bz` + `std/ui_kit.bz`), native desktop GUI (`std/gui.bz`), SQLite/Postgres, and **Bazic Orange & Black** design defaults.

---

## 1. Install on Windows (30 Seconds)

From the repository root:
```powershell
.\install.ps1
```
Open a new terminal and verify your toolchain:
```powershell
bazic doctor
```

---

## 2. Create Your First Project

```powershell
bazic new web my-app
cd my-app
bazic dev
```
Other built-in templates: `api`, `cli`, `desktop`, `lib`.

---

## 3. Core Syntax at a Glance

```bazic
import "std";

struct User {
    name: string;
    age: int;
}

fn greet(u: User): string {
    return "Hello, " + u.name + " (" + str(u.age) + ")";
}

fn main(): void {
    let items: []string = ["fast", "native"];
    items = push(items, "bazic");

    let cfg: Map[string, string] = Map[string, string] {};
    cfg["theme"] = "bazic-orange";

    let u = User{ name: "Churchill", age: 20 };
    println(greet(u));
    println("Items: " + str(len(items)));
}
```
Compile to a standalone native binary:
```powershell
bazic build --backend llvm -o app.exe main.bz
.\app.exe
```

---

## 4. Build a Full-Stack Native Web App (Bazic Orange & Black)

```bazic
import "std";

fn render_home(_: WebCtx): VNode {
    return bz_container([
        bz_hero("BAZIC", "Ship Native Web Apps", "Compiled straight to machine code via LLVM.", bz_no_children())
    ]);
}

fn api_health(_: WebCtx): WebResp {
    return web_resp_json(200, "{\"ok\":true}");
}

fn main(): void {
    let app = webapp_new("My Bazic App");
    app = webapp_theme(app, "bazic-orange");
    app = webapp_page(app, "/", render_home);
    app = webapp_api(app, "GET", "/api/health", api_health);
    let _ = webapp_listen(app, "127.0.0.1:8080");
}
```

---

## 5. Official First-Party Packages (`packages/`)

Add any official package with `bazic pkg add <name> <path-to-packages>/<name> && bazic pkg sync`:

| Category | Packages |
| :--- | :--- |
| **Config & Data** | `bazic_env`, `bazic_toml`, `bazic_csv`, `bazic_cache` |
| **Web & API** | `bazic_validate`, `bazic_router`, `bazic_auth`, `bazic_sse`, `bazic_seo`, `bazic_pay` |
| **Data & Jobs** | `bazic_orm`, `bazic_queue` |
| **CLI, Logging & Testing** | `bazic_cli`, `bazic_log`, `bazic_testkit` |
| **AI & Agents** | `bazic_ai` |

---

## 6. Editor Support & Bazic Studio
- **VS Code**: Load `editors/vscode-bazic/` for `.bz` highlighting, snippets, on-save diagnostics, and `bazic fmt`.
- **Neovim / Zed / Helix**: Use `editors/tree-sitter-bazic/`.
- **AI Visual Builder**: Launch `studio/` (or `C:\Users\Ipeh\Documents\bazic-studio\start-studio.bat`) for the Antigravity-style Bazic Studio with live preview & Click-to-Edit AST inspection.
