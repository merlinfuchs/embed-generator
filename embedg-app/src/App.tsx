import { type ReactNode, Suspense } from "react";
import { Route, Routes, Navigate } from "react-router-dom";
import { ToastContainer } from "./util/toasts";
import EditorView from "./views/editor/editor";
import MessageSettingsView from "./views/editor/messageSettings";
import ShareView from "./views/editor/share";
import EditorSideNav from "./components/SideNav";
import MobileBottomBar from "./components/MobileBottomBar";
import UpsellPopup from "./components/UpsellPopup";
import ConfirmOnExit from "./components/ConfirmOnExit";
import LoginErrorHandler from "./components/LoginErrorHandler";
import PageTitle from "./components/PageTitle";
import { lazyView } from "./util/lazyView";

const LazyJsonView = lazyView(() => import("./views/editor/json"));
const LazyNewMessageView = lazyView(() => import("./views/editor/new"));
const LazyAssistantView = lazyView(() => import("./views/editor/assistant"));
const LazyMessagesView = lazyView(() => import("./views/messages"));
const LazyPremiumView = lazyView(() => import("./views/premium"));
const LazyShareRestoreView = lazyView(
  () => import("./views/editor/shareRestore"),
);
const LazyDataRestoreView = lazyView(
  () => import("./views/editor/dataRestore"),
);
const LazySettingsView = lazyView(() => import("./views/settings"));
const LazyAppSettingsView = lazyView(() => import("./views/appSettings"));
const LazyCommandsView = lazyView(() => import("./views/commands"));
const LazyFormsView = lazyView(() => import("./views/forms"));
const LazyScheduledMessagesView = lazyView(() => import("./views/scheduled"));
const LazyStickyMessagesView = lazyView(() => import("./views/sticky"));
const LazyToolsView = lazyView(() => import("./views/tools"));
const LazyColoredTextToolView = lazyView(
  () => import("./views/tools/coloredText"),
);
const LazyWebhookInfoToolView = lazyView(
  () => import("./views/tools/webhookInfo"),
);
const LazyEmbedLinksToolView = lazyView(
  () => import("./views/tools/embedLinks"),
);
const LazyTimestampsToolView = lazyView(
  () => import("./views/tools/timestamps"),
);
const LazySnowflakeToolView = lazyView(() => import("./views/tools/snowflake"));

function SuspendedView({ children }: { children: ReactNode }) {
  return <Suspense>{children}</Suspense>;
}

function App() {
  return (
    <div className="h-[100dvh] w-[100dvw] overflow-y-auto">
      <UpsellPopup />
      <ConfirmOnExit />
      <LoginErrorHandler />
      <PageTitle />
      {/* Room for the bottom bar on screens without the sidebar. */}
      <div className="flex h-full pb-[calc(3.75rem+env(safe-area-inset-bottom))] lg:pb-0">
        <EditorSideNav />
        <Routes>
          <Route path="/editor" element={<EditorView />}>
            <Route
              path="new"
              element={
                <SuspendedView>
                  <LazyNewMessageView />
                </SuspendedView>
              }
            />
            <Route
              path="json"
              element={
                <SuspendedView>
                  <LazyJsonView />
                </SuspendedView>
              }
            />
            <Route
              path="assistant"
              element={
                <SuspendedView>
                  <LazyAssistantView />
                </SuspendedView>
              }
            />

            <Route path="share" element={<ShareView />} />
            <Route path="settings" element={<MessageSettingsView />} />
            <Route
              path="open"
              element={
                <SuspendedView>
                  <LazyDataRestoreView />
                </SuspendedView>
              }
            />
            <Route
              path="share/:sharedMessageId"
              element={
                <SuspendedView>
                  <LazyShareRestoreView />
                </SuspendedView>
              }
            />
          </Route>
          <Route
            path="/messages"
            element={
              <SuspendedView>
                <LazyMessagesView />
              </SuspendedView>
            }
          />
          <Route
            path="/commands"
            element={
              <SuspendedView>
                <LazyCommandsView />
              </SuspendedView>
            }
          />
          <Route
            path="/forms"
            element={
              <SuspendedView>
                <LazyFormsView />
              </SuspendedView>
            }
          />
          <Route
            path="/scheduled"
            element={
              <SuspendedView>
                <LazyScheduledMessagesView />
              </SuspendedView>
            }
          />
          <Route
            path="/sticky"
            element={
              <SuspendedView>
                <LazyStickyMessagesView />
              </SuspendedView>
            }
          />
          <Route
            path="/tools"
            element={
              <SuspendedView>
                <LazyToolsView />
              </SuspendedView>
            }
          />
          <Route
            path="/tools/colored-text"
            element={
              <SuspendedView>
                <LazyColoredTextToolView />
              </SuspendedView>
            }
          />
          <Route
            path="/tools/webhook-info"
            element={
              <SuspendedView>
                <LazyWebhookInfoToolView />
              </SuspendedView>
            }
          />
          <Route
            path="/tools/embed-links"
            element={
              <SuspendedView>
                <LazyEmbedLinksToolView />
              </SuspendedView>
            }
          />
          <Route
            path="/tools/timestamps"
            element={
              <SuspendedView>
                <LazyTimestampsToolView />
              </SuspendedView>
            }
          />
          <Route
            path="/tools/snowflake"
            element={
              <SuspendedView>
                <LazySnowflakeToolView />
              </SuspendedView>
            }
          />
          <Route
            path="/premium"
            element={
              <SuspendedView>
                <LazyPremiumView />
              </SuspendedView>
            }
          />
          <Route
            path="/settings/:tab?"
            element={
              <SuspendedView>
                <LazySettingsView />
              </SuspendedView>
            }
          />
          <Route
            path="/app-settings"
            element={
              <SuspendedView>
                <LazyAppSettingsView />
              </SuspendedView>
            }
          />

          <Route
            path="*"
            element={
              <Navigate
                replace
                to={{
                  pathname: "/editor",
                  search: location.search,
                }}
              />
            }
          />
        </Routes>
      </div>
      <MobileBottomBar />
      <ToastContainer />
    </div>
  );
}

export default App;
