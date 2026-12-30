import { expect, it } from "vitest";
import definitions from "../../../core/clientcatalog/clients.json";
import {
  sharedSkillTools,
  requestClient,
  skillClientId,
  tokenClientIds,
  updateClientIds,
} from "./client-catalog";
import { clientBrandMark } from "./client-setup-clients";
import { clientConfigClients } from "./client-config-model";
import { CLIENT_TYPES } from "./request-record-model";

it("maps every request type to exactly one catalog product without changing the wire IDs", () => {
  const types = definitions.flatMap(({ request }) =>
    request ? [request.type] : [],
  );
  expect(types.sort()).toEqual(
    CLIENT_TYPES.filter((type) => type !== "unknown").sort(),
  );
  expect(requestClient("unknown")).toBeUndefined();
  expect(requestClient("claude_code")?.id).toBe("claude");
  expect(requestClient("gemini_cli")?.id).toBe("gemini");
  expect(requestClient("grok_cli")).toEqual({
    id: skillClientId("grok"),
    name: "Grok CLI",
  });
  expect(requestClient("deepseek_harness")?.id).toBe(skillClientId("dsh"));
  expect(requestClient("copilot")?.name).toBe("GitHub Copilot");
});

it("keeps the same identity across tokens, requests, updates and ACP", () => {
  for (const id of updateClientIds) {
    expect(tokenClientIds).toContain(id);
  }
  const pi = skillClientId("pi");
  expect(clientConfigClients).toContain(pi);
  expect(requestClient("pi")?.id).toBe(pi);
  expect(updateClientIds).toEqual(["codex", "claude", "cursor", "pi"]);
  expect(clientBrandMark("constructor")).toBeUndefined();
  expect(clientBrandMark("__proto__")).toBeUndefined();
});

it("identifies oi consistently as a skill host, shared agent and caller", () => {
  const id = skillClientId("oi");
  expect(sharedSkillTools).toContain("oi");
  expect(requestClient("oi")?.id).toBe(id);
  expect(clientBrandMark(id)).toBeDefined();
});
