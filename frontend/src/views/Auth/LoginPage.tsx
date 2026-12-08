import { useState } from "react";
import type { FormEvent } from "react";
import { login } from "../../packages/modules/Canteen/services/auth.service";
import "./LoginPage.css";

type LoginRole = "student" | "admin";

interface LoginPageProps {
  onLogin: (role: string, token?: string) => void;
  onRegister: () => void;
}

const LoginPage = ({ onLogin, onRegister }: LoginPageProps) => {
  const [role, setRole] = useState<LoginRole>("student");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const handleLogin = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!email.trim() || !password.trim()) {
      setError("Please enter your email and password");
      return;
    }
    setLoading(true);
    setError("");
    try {
      const result = await login({ email: email.trim(), password });
      const resolvedRole = (result.role ?? role).toLowerCase();

      if (role === "admin" && resolvedRole !== "admin") {
        setError("This account does not have Admin access.");
        return;
      }

      onLogin(resolvedRole, result.token);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed. Please try again.");
    } finally {
      setLoading(false);
    }
  };

  const handleRoleChange = (selectedRole: LoginRole) => {
    setRole(selectedRole);
    setEmail("");
    setPassword("");
    setShowPassword(false);
    setError("");
  };

  return (
    <div className="login-page">
      <div className="login-card">
        <div className="login-logo">🍽️</div>

        <h1>Welcome Back!</h1>

        <p className="login-subtitle">
          Sign in to your Canteen Menu account
        </p>

        <div className="login-role-selector">
          <button
            type="button"
            className={role === "student" ? "role-button active" : "role-button"}
            onClick={() => handleRoleChange("student")}
          >
            Student
          </button>

          <button
            type="button"
            className={role === "admin" ? "role-button active" : "role-button"}
            onClick={() => handleRoleChange("admin")}
          >
            Admin
          </button>
        </div>

        <h2>
          {role === "student" ? "Student Login" : "Admin Login"}
        </h2>

        <form onSubmit={handleLogin}>
          <label>Email Address</label>

          <input
            type="email"
            placeholder="Enter your email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />

          <label>Password</label>

          <div className="password-wrapper">
            <input
              type={showPassword ? "text" : "password"}
              placeholder="Enter your password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />

            <button
              type="button"
              onClick={() => setShowPassword(!showPassword)}
            >
              {showPassword ? "Hide" : "Show"}
            </button>
          </div>

          {error && <p className="login-error">{error}</p>}

          <button type="submit" className="login-button" disabled={loading}>
            {loading ? "Signing in…" : `Sign In as ${role === "student" ? "Student" : "Admin"}`}
          </button>
        </form>

        {role === "student" && (
          <p className="login-register-link">
            New student?{" "}
            <button type="button" className="register-link-btn" onClick={onRegister}>
              Create Student Account
            </button>
          </p>
        )}

        <p className="login-footer">
          Canteen Menu Management System
        </p>
      </div>
    </div>
  );
};

export default LoginPage;
