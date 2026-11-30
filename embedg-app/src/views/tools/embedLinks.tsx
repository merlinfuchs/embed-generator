import PageHeader from "../../components/PageHeader";
import ToolsEmbedLinks from "../../components/ToolsEmbedLinks";

export default function EmbedLinksToolView() {
  return (
    <div className="overflow-y-auto w-full">
      <div className="flex flex-col max-w-5xl mx-auto px-4 w-full my-5 mb-20 lg:mt-10 space-y-20">
        <div>
          <PageHeader
            back={{ to: "/tools", label: "Utility Tools" }}
            title="Embed Links"
          >
            Embed links are a way to share rich embeds with others without
            needing to send the actual embed. They only support a subset of the
            features of the actual embeds but can be send anywhere.
          </PageHeader>
          <ToolsEmbedLinks />
        </div>
      </div>
    </div>
  );
}
