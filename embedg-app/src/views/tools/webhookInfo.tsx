import PageHeader from "../../components/PageHeader";
import ToolsWebhookInfo from "../../components/ToolsWebhookInfo";

export default function WebhookInfoToolView() {
  return (
    <div className="overflow-y-auto w-full">
      <div className="flex flex-col max-w-5xl mx-auto px-4 w-full my-5 mb-20 lg:mt-10 space-y-20">
        <div>
          <PageHeader
            back={{ to: "/tools", label: "Utility Tools" }}
            title="Webhook Info"
          >
            Discord webhooks are a great way to send messages to Discord
            channels without a bot. This tool lets you easily inspect and get
            information about a webhook.
          </PageHeader>
          <ToolsWebhookInfo />
        </div>
      </div>
    </div>
  );
}
