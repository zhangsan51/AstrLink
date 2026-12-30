import { useT } from "./i18n";
import { PageHeader } from "./PageHeader";

export function WebAgentTools() {
  const t = useT();
  return (
    <div className="flex h-full min-h-0 flex-col gap-2 overflow-hidden">
      <PageHeader title={t("nav.agentTools")} />
    </div>
  );
}
