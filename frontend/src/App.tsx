import { useState } from "react";
import Header from "./packages/partials/Header";
import Footer from "./packages/partials/Footer";
import MenuPage from "./views/Menu/MenuPage";
import LoginPage from "./views/Auth/LoginPage";
import RegisterPage from "./views/Auth/RegisterPage";
import { RBACProvider } from "./packages/rbac";
import type { Role } from "./packages/rbac";
import { sessionStore } from "./api";
import "./App.css";

const VALID_ROLES: Role[] = ["admin", "student"];

type View = "login" | "register";

function App() {
  const [role, setRole] = useState<Role | null>(() => sessionStore.getRole());
  const [view, setView] = useState<View>("login");

  const handleLogin = (incoming: string, token = "") => {
    const normalized = typeof incoming === "string"
      ? incoming.trim().toLowerCase()
      : "";
    const trimmedToken = typeof token === "string" ? token.trim() : "";

    if (!VALID_ROLES.includes(normalized as Role) || !trimmedToken) {
      sessionStore.clear();
      setRole(null);
      throw new Error("Authentication failed. The server did not return a valid role or token.");
    }

    const authenticatedRole = normalized as Role;
    sessionStore.save({ role: authenticatedRole, token: trimmedToken });
    setRole(authenticatedRole);
  };

  const handleLogout = () => {
    sessionStore.clear();
    setRole(null);
    setView("login");
  };

  if (!role) {
    if (view === "register") {
      return <RegisterPage onBack={() => setView("login")} />;
    }
    return (
      <LoginPage
        onLogin={handleLogin}
        onRegister={() => setView("register")}
      />
    );
  }

  return (
    <RBACProvider role={role}>
      <Header onLogout={handleLogout} />
      <main className="main-content">
        <MenuPage />
      </main>
      <Footer />
    </RBACProvider>
  );
}

export default App;
