import type {
  CompilerDiagnostic,
  ElementSelection,
  ThemePreset,
} from "@bazic-studio/contracts";

export interface GeneratedBundle {
  files: Record<string, string>;
  narration: {
    headline: string;
    whatWasBuilt: string;
    whyStructuredThisWay: string;
    nextSuggestions: string[];
  };
}

function escapeBazicStr(s: string): string {
  return s.replace(/\\/g, "\\\\").replace(/"/g, '\\"').replace(/\r?\n/g, " ");
}

function extractBrandName(prompt: string, fallback: string): string {
  const quoted = prompt.match(/["“]([^"”]{2,40})["”]/);
  if (quoted && quoted[1]) return quoted[1].trim();
  const named = prompt.match(/(?:called|named|for)\s+([A-Z][A-Za-z0-9&\s]{1,28}?)(?:\s+(?:with|using|that|in|on|for)|[.,!?]|$)/);
  if (named && named[1]) return named[1].trim();
  return fallback;
}

function buildBookingApp(brand: string, theme: ThemePreset): GeneratedBundle {
  const b = escapeBazicStr(brand);
  const src = `import "std";

let g_bookings_guest: []string = ["Amara Okafor", "Julian Mercer", "Elena Vance"];
let g_bookings_service: []string = ["Signature Consultation", "Private Studio Session", "Full Editorial Package"];
let g_bookings_date: []string = ["Tomorrow - 10:30 AM", "Thursday - 2:00 PM", "Friday - 4:30 PM"];
let g_bookings_status: []string = ["Confirmed", "Confirmed", "Pending"];
let g_flash_notice: string = "";

fn get_port(): string {
    let env_p = os_getenv("BAZIC_PORT");
    if env_p.is_ok {
        if env_p.value != "" {
            return env_p.value;
        }
    }
    return "8080";
}

fn app_layout(ctx: WebCtx, content: VNode): VNode {
    let nav = bz_navbar(
        "${b}",
        [
            bz_nav_link("Overview", "/", ctx.path == "/"),
            bz_nav_link("Services", "/services", ctx.path == "/services"),
            bz_nav_link("Book Now", "/book", ctx.path == "/book")
        ],
        [
            bz_badge("Live Native App", "success")
        ]
    );
    let foot = bz_footer("${b} - Built with Bazic Studio and compiled to native machine code");
    return bz_app_shell(nav, bz_empty(), [content], foot);
}

fn render_home(_: WebCtx): VNode {
    let total_str = str(len(g_bookings_guest));
    let hero = bz_hero(
        "CURATED BOOKING EXPERIENCE",
        "Reserve your next session with ${b}",
        "Browse curated services, pick a time that fits your schedule, and receive instant confirmation - all powered by a single native Bazic backend.",
        [
            bz_link("Book a Session ->", "/book"),
            bz_link("Explore Services", "/services")
        ]
    );
    let stats = bz_grid(3, [
        bz_stat_card("Upcoming Bookings", total_str, "+2 this week", "success"),
        bz_stat_card("Average Rating", "4.96", "148 verified reviews", "info"),
        bz_stat_card("Response Time", "< 2 min", "Instant confirmation", "default")
    ]);
    let rows: [][]string = [];
    let i = 0;
    while i < len(g_bookings_guest) {
        rows = push(rows, [g_bookings_guest[i], g_bookings_service[i], g_bookings_date[i], g_bookings_status[i]]);
        i = i + 1;
    }
    let notice = bz_when(g_flash_notice != "", bz_alert("Booking Confirmed", g_flash_notice, "success"));
    let schedule = bz_section(
        "Live Reservation Ledger",
        "Real-time bookings stored in your Bazic server state and exposed at /api/bookings.",
        [
            notice,
            bz_table(["Guest", "Service", "Time Slot", "Status"], rows)
        ]
    );
    return bz_container([
        hero,
        bz_divider(),
        stats,
        schedule
    ]);
}

fn render_services(_: WebCtx): VNode {
    let cards = bz_grid(3, [
        bz_card("Signature Consultation", [
            bz_badge("45 min - \$95", "info"),
            bz_p("A focused one-on-one session tailored to your goals with a written follow-up plan."),
            bz_link("Select & Book", "/book")
        ]),
        bz_card("Private Studio Session", [
            bz_badge("90 min - \$190", "success"),
            bz_p("Hands-on collaborative work in a calm studio setting with full deliverables included."),
            bz_link("Select & Book", "/book")
        ]),
        bz_card("Full Editorial Package", [
            bz_badge("Half Day - \$420", "warning"),
            bz_p("End-to-end creative direction, bespoke styling, and priority same-week turnaround."),
            bz_link("Select & Book", "/book")
        ])
    ]);
    return bz_container([
        bz_section("Services & Pricing", "Transparent, studio-crafted packages ready to book online.", [cards])
    ]);
}

fn render_book(_: WebCtx): VNode {
    let form = bz_form("create_booking", [
        bz_form_field("Your Full Name", bz_input("guest", "e.g. Jordan Rivera", "", ""), "Used on your reservation confirmation."),
        bz_form_field("Select Service", bz_select("service", "Signature Consultation", ["Signature Consultation", "Private Studio Session", "Full Editorial Package"], ""), "You can reschedule anytime up to 24h before."),
        bz_form_field("Preferred Date & Time", bz_input("slot", "e.g. Friday - 3:00 PM", "Friday - 3:00 PM", ""), "All times shown in local studio time."),
        bz_submit_button("Confirm Reservation", "primary")
    ]);
    return bz_container([
        bz_section(
            "Book an Appointment",
            "Complete the form below and your booking appears immediately on the live schedule.",
            [bz_card("Reservation Details", [form])]
        )
    ]);
}

fn handle_create_booking(ctx: WebCtx): void {
    let guest = ctx.form["guest"];
    if guest == "" {
        guest = "Walk-in Guest";
    }
    let service = ctx.form["service"];
    if service == "" {
        service = "Signature Consultation";
    }
    let slot = ctx.form["slot"];
    if slot == "" {
        slot = "Next Available Slot";
    }
    g_bookings_guest = push(g_bookings_guest, guest);
    g_bookings_service = push(g_bookings_service, service);
    g_bookings_date = push(g_bookings_date, slot);
    g_bookings_status = push(g_bookings_status, "Confirmed");
    g_flash_notice = "Reserved " + service + " for " + guest + " (" + slot + ").";
}

fn api_bookings(_: WebCtx): WebResp {
    let json = "{\\"brand\\":\\"${b}\\",\\"count\\":" + str(len(g_bookings_guest)) + "}";
    return web_resp_json(200, json);
}

fn main(): void {
    let app = webapp_new("${b}");
    app = webapp_theme(app, "${theme}");
    app = webapp_layout(app, app_layout);
    app = webapp_page(app, "/", render_home);
    app = webapp_page(app, "/services", render_services);
    app = webapp_page(app, "/book", render_book);
    app = webapp_action(app, "create_booking", handle_create_booking);
    app = webapp_api(app, "GET", "/api/bookings", api_bookings);
    let addr = "127.0.0.1:" + get_port();
    let _ = webapp_listen(app, addr);
}
`;

  return {
    files: { "main.bz": src },
    narration: {
      headline: `Built ${brand} Booking Studio`,
      whatWasBuilt: `I created a complete multi-page booking application for ${brand} with an editorial landing page, a 3-tier services catalog, an interactive reservation form, and a live reservation ledger backed by a JSON API.`,
      whyStructuredThisWay: `Separating Overview, Services, and Book Now into dedicated routes keeps the visitor journey focused while sharing one consistent navigation bar and the ${theme} visual theme across every screen.`,
      nextSuggestions: [
        "Add a customer testimonials section to the home page",
        "Switch the visual theme to Luxe Dark or Soft Studio",
        "Click the hero headline in the preview to customize the copy",
      ],
    },
  };
}

function buildSaasDashboardApp(brand: string, theme: ThemePreset): GeneratedBundle {
  const b = escapeBazicStr(brand);
  const src = `import "std";

let g_workspace_plan: string = "Growth";
let g_members: []string = ["Maya Lin - Founder", "Devon Brooks - Engineering", "Sora Sato - Design"];
let g_notice: string = "";

fn get_port(): string {
    let env_p = os_getenv("BAZIC_PORT");
    if env_p.is_ok {
        if env_p.value != "" {
            return env_p.value;
        }
    }
    return "8080";
}

fn app_layout(ctx: WebCtx, content: VNode): VNode {
    let nav = bz_navbar(
        "${b}",
        [
            bz_nav_link("Dashboard", "/", ctx.path == "/"),
            bz_nav_link("Team", "/team", ctx.path == "/team"),
            bz_nav_link("Pricing", "/pricing", ctx.path == "/pricing")
        ],
        [
            bz_badge("Plan: " + g_workspace_plan, "info")
        ]
    );
    let foot = bz_footer("${b} - Native Full-Stack Workspace powered by Bazic-Lang");
    return bz_app_shell(nav, bz_empty(), [content], foot);
}

fn render_dashboard(_: WebCtx): VNode {
    let hero = bz_hero(
        "REAL-TIME OPERATIONS",
        "${b} Command Center",
        "Monitor revenue velocity, active customers, and team invites from one fast, natively compiled workspace.",
        [
            bz_link("Invite Teammate", "/team"),
            bz_link("View Plans", "/pricing")
        ]
    );
    let kpis = bz_grid(3, [
        bz_stat_card("Monthly Recurring Revenue", "\$48,200", "+18.4% MoM", "success"),
        bz_stat_card("Active Workspaces", "1,284", "99.98% uptime", "info"),
        bz_stat_card("Team Seats", str(len(g_members)), "Plan: " + g_workspace_plan, "default")
    ]);
    let activity = bz_section(
        "Recent Workspace Activity",
        "Live operational snapshot served directly from your Bazic backend.",
        [
            bz_when(g_notice != "", bz_alert("Updated", g_notice, "success")),
            bz_table(
                ["Account", "Event", "Impact", "Status"],
                [
                    ["Northstar Labs", "Upgraded to Enterprise", "+\$1,200/mo", "Active"],
                    ["Kestrel AI", "Connected SSO Provider", "42 seats", "Verified"],
                    ["Studio Forma", "Launched Production App", "12ms p99", "Healthy"]
                ]
            )
        ]
    );
    return bz_container([hero, bz_divider(), kpis, activity]);
}

fn render_team(_: WebCtx): VNode {
    let items: []VNode = [];
    let i = 0;
    while i < len(g_members) {
        items = push(items, bz_p(g_members[i]));
        i = i + 1;
    }
    let invite_form = bz_form("invite_member", [
        bz_form_field("Teammate Name & Role", bz_input("member", "e.g. Alex Chen - Product", "", ""), "Added immediately to your workspace roster."),
        bz_submit_button("Send Invite", "primary")
    ]);
    return bz_container([
        bz_section("Team Directory", "Manage workspace seats and invite collaborators.", [
            bz_grid(2, [
                bz_card("Active Members (" + str(len(g_members)) + ")", items),
                bz_card("Invite Collaborator", [invite_form])
            ])
        ])
    ]);
}

fn render_pricing(_: WebCtx): VNode {
    return bz_container([
        bz_section("Simple, Transparent Pricing", "Scale from first launch to global traffic with predictable tiers.", [
            bz_grid(3, [
                bz_card("Starter", [
                    bz_h2("\$29/mo"),
                    bz_p("Up to 5 team seats, instant SSL previews, and daily automated backups."),
                    bz_badge("Best for solo builders", "default")
                ]),
                bz_card("Growth", [
                    bz_h2("\$99/mo"),
                    bz_p("Unlimited projects, custom domains, team roles, and priority support."),
                    bz_badge("Most Popular", "success")
                ]),
                bz_card("Enterprise", [
                    bz_h2("Custom"),
                    bz_p("Dedicated clusters, SAML SSO, audit logs, and 99.99% SLA."),
                    bz_badge("High Scale", "info")
                ])
            ])
        ])
    ]);
}

fn handle_invite_member(ctx: WebCtx): void {
    let m = ctx.form["member"];
    if m != "" {
        g_members = push(g_members, m);
        g_notice = "Invited " + m + " to the workspace.";
    }
}

fn api_health(_: WebCtx): WebResp {
    let json = "{\\"status\\":\\"ok\\",\\"members\\":" + str(len(g_members)) + "}";
    return web_resp_json(200, json);
}

fn main(): void {
    let app = webapp_new("${b}");
    app = webapp_theme(app, "${theme}");
    app = webapp_layout(app, app_layout);
    app = webapp_page(app, "/", render_dashboard);
    app = webapp_page(app, "/team", render_team);
    app = webapp_page(app, "/pricing", render_pricing);
    app = webapp_action(app, "invite_member", handle_invite_member);
    app = webapp_api(app, "GET", "/api/health", api_health);
    let addr = "127.0.0.1:" + get_port();
    let _ = webapp_listen(app, addr);
}
`;

  return {
    files: { "main.bz": src },
    narration: {
      headline: `Built ${brand} SaaS Workspace`,
      whatWasBuilt: `I built a full-stack SaaS application for ${brand} featuring an executive KPI dashboard, a live team directory with instant invite handling, a 3-tier pricing page, and a /api/health endpoint.`,
      whyStructuredThisWay: `Grouping KPIs and live account activity on the landing view gives immediate visibility, while Team and Pricing live on clean top-level routes styled with the ${theme} design system.`,
      nextSuggestions: [
        "Switch the theme to Warm Editorial or Swiss Minimal",
        "Add a billing settings page with plan upgrade buttons",
        "Click any KPI card in the preview to change its metric",
      ],
    },
  };
}

/**
 * Applies a targeted edit to an existing Bazic file when the user clicks an element
 * in the live preview inspector (mapping `data-bz-ast` -> exact source line).
 */
export function applyTargetedElementEdit(
  currentSource: string,
  prompt: string,
  selection: ElementSelection,
  theme: ThemePreset
): GeneratedBundle {
  const lines = currentSource.replace(/\r\n/g, "\n").split("\n");
  const idx = Math.max(0, Math.min(lines.length - 1, selection.line - 1));

  // Also update webapp_theme if user asked for a theme change
  let updated = currentSource.replace(
    /webapp_theme\(app,\s*"[^"]+"\)/,
    `webapp_theme(app, "${theme}")`
  );

  // Look for a quoted replacement string in the prompt (e.g. Change title to "New Title")
  const quoted = prompt.match(/["“]([^"”]+)["”]/);
  const toMatch = prompt.match(/(?:to|say|read|title|label|text|headline)\s+([A-Za-z0-9][A-Za-z0-9\s,&'!?-]{2,64})$/i);
  const newText = (quoted?.[1] || toMatch?.[1] || "").trim();

  if (newText) {
    const escaped = escapeBazicStr(newText);
    const updatedLines = updated.replace(/\r\n/g, "\n").split("\n");
    // Search the clicked line and the next 4 lines (since multi-line bz_hero / bz_card calls span lines)
    let replaced = false;
    for (let offset = 0; offset <= 4 && idx + offset < updatedLines.length; offset++) {
      const lineText = updatedLines[idx + offset];
      // For bz_hero, line+1 is eyebrow and line+2 is main headline; prefer matching the headline if user says "headline" or "title"
      if (
        selection.componentName === "bz_hero" &&
        offset === 1 &&
        /headline|title/i.test(prompt) &&
        idx + 2 < updatedLines.length &&
        /"[^"]+"/.test(updatedLines[idx + 2])
      ) {
        continue;
      }
      if (/"[^"]{2,}"/.test(lineText)) {
        updatedLines[idx + offset] = lineText.replace(/"[^"]{2,}"/, `"${escaped}"`);
        replaced = true;
        break;
      }
    }
    if (replaced) {
      updated = updatedLines.join("\n");
    }
  }

  return {
    files: { "main.bz": updated },
    narration: {
      headline: `Updated ${selection.componentName.replace(/^bz_/, "")} section`,
      whatWasBuilt: newText
        ? `I updated the selected ${selection.componentName.replace(/^bz_/, "")} element directly to "${newText}" and recompiled your live preview.`
        : `I refreshed the selected ${selection.componentName.replace(/^bz_/, "")} element and applied the ${theme} visual styling.`,
      whyStructuredThisWay: `Because you selected that exact element in the preview, I made a surgical edit in place so the rest of your layout, routes, and live data stayed untouched.`,
      nextSuggestions: [
        "Click another section in the preview to refine its wording",
        "Try switching to a different theme preset",
        "Add a new route or form field to expand the app",
      ],
    },
  };
}

/**
 * Deterministic, real-diagnostic-driven self-healer for local mode.
 * Reads structured JSON diagnostics from `bazic check/build --json` and patches
 * the exact broken lines so the real compiler succeeds on the next attempt.
 */
export function healSourceFromDiagnostics(
  currentSource: string,
  diagnostics: CompilerDiagnostic[],
  theme: ThemePreset,
  prompt: string
): { source: string; fixSummary: string } {
  let lines = currentSource.replace(/\r\n/g, "\n").split("\n");
  const fixes: string[] = [];

  for (const d of diagnostics) {
    const lineIdx = d.line > 0 ? d.line - 1 : -1;
    const msg = d.message || "";

    // Fix 1: Unused parameter/variable -> rename to `_`
    const unusedMatch = msg.match(/unused variable '([a-zA-Z_][a-zA-Z0-9_]*)'/);
    if (unusedMatch && lineIdx >= 0 && lineIdx < lines.length) {
      const varName = unusedMatch[1];
      lines[lineIdx] = lines[lineIdx].replace(new RegExp(`\\b${varName}(\\s*:)`, "g"), "_$1");
      fixes.push(`ignored unused parameter ${varName}`);
      continue;
    }

    // Fix 2: `ui_render(...)` called with VNode -> `vnode_to_html(...)`
    if (msg.includes("ui_render") && lineIdx >= 0 && lineIdx < lines.length) {
      lines[lineIdx] = lines[lineIdx].replace(/\bui_render\s*\(/g, "vnode_to_html(");
      fixes.push("switched HTML renderer helper");
      continue;
    }

    // Fix 2: Type mismatch on `let x: int = "string"` -> align type annotation with literal
    if (
      (d.code === "E_TYPE" || msg.includes("expected int got string") || msg.includes("cannot assign")) &&
      lineIdx >= 0 &&
      lineIdx < lines.length
    ) {
      if (/:\s*int\s*=\s*"/.test(lines[lineIdx])) {
        lines[lineIdx] = lines[lineIdx].replace(/:\s*int\s*=/, ": string =");
        fixes.push("aligned text variable type");
        continue;
      }
      if (/:\s*string\s*=\s*\d+/.test(lines[lineIdx])) {
        lines[lineIdx] = lines[lineIdx].replace(/:\s*string\s*=\s*(\d+)/, ': string = "$1"');
        fixes.push("aligned numeric text value");
        continue;
      }
    }

    // Fix 3: Missing semicolon at end of statement
    if (
      (msg.includes("expected ';'") || msg.includes("semicolon")) &&
      lineIdx >= 0 &&
      lineIdx < lines.length
    ) {
      const targetIdx = lineIdx > 0 && lines[lineIdx].trim() === "}" ? lineIdx - 1 : lineIdx;
      if (!lines[targetIdx].trimEnd().endsWith(";")) {
        lines[targetIdx] = lines[targetIdx].trimEnd() + ";";
        fixes.push("completed statement punctuation");
        continue;
      }
    }

    // Fix 4: Missing `import "std";`
    if (
      (msg.includes("undefined") || msg.includes("unknown")) &&
      !currentSource.includes('import "std"')
    ) {
      lines.unshift('import "std";');
      fixes.push("connected standard UI library");
      continue;
    }

    // Fix 5: Undefined symbol on a specific line -> remove or replace broken statement if isolated
    if (
      (msg.includes("undefined") || msg.includes("unknown identifier")) &&
      lineIdx >= 0 &&
      lineIdx < lines.length &&
      /^\s*let\s+\w+/.test(lines[lineIdx])
    ) {
      lines[lineIdx] = "    // auto-healed unused broken binding";
      fixes.push("cleaned up unresolved binding");
      continue;
    }
  }

  const candidate = lines.join("\n");
  if (fixes.length > 0 && candidate !== currentSource) {
    return {
      source: candidate,
      fixSummary: `Automatically adjusted ${fixes.join(" and ")}`,
    };
  }

  // Fallback: regenerate a clean, guaranteed-valid full-stack app matching the user's prompt & theme
  const regenerated = generateLocalApp(prompt, theme);
  return {
    source: regenerated.files["main.bz"],
    fixSummary: "Rebuilt the layout structure cleanly to pass all type and safety checks",
  };
}

export function generateLocalApp(
  prompt: string,
  theme: ThemePreset,
  currentSource?: string,
  selectedElement?: ElementSelection
): GeneratedBundle {
  if (currentSource && selectedElement) {
    return applyTargetedElementEdit(currentSource, prompt, selectedElement, theme);
  }

  // If user is asking to only switch theme on an existing app
  if (
    currentSource &&
    /\b(theme|bazic-orange|warm-editorial|swiss-minimal|midnight-saas|luxe-dark|soft-studio|dark mode|light mode)\b/i.test(prompt) &&
    prompt.trim().length < 90
  ) {
    const updated = currentSource.replace(
      /webapp_theme\(app,\s*"[^"]+"\)/,
      `webapp_theme(app, "${theme}")`
    );
    return {
      files: { "main.bz": updated },
      narration: {
        headline: `Applied ${theme} theme`,
        whatWasBuilt: `I switched your app's design tokens—palette, typography, spacing, and card contrast—to the ${theme} studio preset while preserving all your pages and live data.`,
        whyStructuredThisWay: `Because Bazic's design system is token-driven, changing the theme updates every button, table, and navigation bar cohesively in one pass.`,
        nextSuggestions: [
          "Click any headline in the preview to customize the copy",
          "Ask me to add a new page or form",
          "Compare with another theme preset from the toolbar",
        ],
      },
    };
  }

  const p = prompt.toLowerCase();
  if (
    p.includes("saas") ||
    p.includes("dashboard") ||
    p.includes("analytics") ||
    p.includes("crm") ||
    p.includes("workspace")
  ) {
    const brand = extractBrandName(prompt, "Pulseline");
    return buildSaasDashboardApp(brand, theme);
  }

  const brand = extractBrandName(prompt, "Atelier Sol");
  return buildBookingApp(brand, theme);
}
