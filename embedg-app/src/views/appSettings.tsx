import PageHeader from "../components/PageHeader";
import SettingsGeneral from "../components/SettingsGeneral";

export default function AppSettingsView() {
  return (
    <div className="overflow-y-auto w-full">
      <div className="max-w-5xl w-full mx-auto px-4 my-5 lg:my-10">
        <PageHeader title="App Settings">
          These are saved in this browser and only apply to you.
        </PageHeader>
        <SettingsGeneral />
      </div>
    </div>
  );
}
