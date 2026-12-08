
import { useState } from "react";
import type { FormEvent } from "react";
import { registerStudent } from "../../packages/modules/Canteen/services/auth.service";
import "./RegisterPage.css";

interface RegisterPageProps {
  onBack: () => void;
}

interface RegisterFields {
  fullName: string;
  email: string;
  studentId: string;
  password: string;
  confirmPassword: string;
}

const EMPTY: RegisterFields = {
  fullName: "",
  email: "",
  studentId: "",
  password: "",
  confirmPassword: "",
};

const MIN_PASSWORD_LENGTH = 8;

const RegisterPage = ({ onBack }: RegisterPageProps) => {
  const [fields, setFields] = useState<RegisterFields>(EMPTY);
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirm, setShowConfirm] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [success, setSuccess] = useState(false);

  const set = (key: keyof RegisterFields) =>
    (e: React.ChangeEvent<HTMLInputElement>) => {
      setFields((prev) => ({ ...prev, [key]: e.target.value }));
      setError("");
    };

  const validate = (): string => {
    if (!fields.fullName.trim()) return "Full name is required.";
    if (!fields.email.trim()) return "Email address is required.";
    if (!fields.studentId.trim()) return "Student ID is required.";
    if (fields.password.length < MIN_PASSWORD_LENGTH)
      return `Password must be at least ${MIN_PASSWORD_LENGTH} characters.`;
    if (fields.password !== fields.confirmPassword)
      return "Passwords do not match.";
    return "";
  };

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();

    const validationError = validate();
    if (validationError) {
      setError(validationError);
      return;
    }

    setLoading(true);
    setError("");

    try {
      await registerStudent({
        full_name: fields.fullName.trim(),
        email: fields.email.trim(),
        student_id: fields.studentId.trim(),
        password: fields.password,
      });
      setSuccess(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Registration failed.");
    } finally {
      setLoading(false);
    }
  };

  if (success) {
    return (
      <div className="register-page">
        <div className="register-card">
          <div className="register-logo">✅</div>
          <h1>Account Created!</h1>
          <p className="register-subtitle">
            Your student account has been registered successfully.
          </p>
          <button type="button" className="login-button" style={{ marginTop: 26 }} onClick={onBack}>
            Go to Sign In
          </button>
          <p className="login-footer">Canteen Menu Management System</p>
        </div>
      </div>
    );
  }

  return (
    <div className="register-page">
      <div className="register-card">
        <div className="register-logo">🎓</div>

        <h1>Create Account</h1>
        <p className="register-subtitle">Register as a new student</p>

        {error && <p className="register-error">{error}</p>}

        <form onSubmit={handleSubmit}>
          <label htmlFor="reg-name">Full Name</label>
          <input
            id="reg-name"
            type="text"
            placeholder="Enter your full name"
            value={fields.fullName}
            onChange={set("fullName")}
            autoComplete="name"
            disabled={loading}
            required
          />

          <label htmlFor="reg-email">Email Address</label>
          <input
            id="reg-email"
            type="email"
            placeholder="Enter your email"
            value={fields.email}
            onChange={set("email")}
            autoComplete="email"
            disabled={loading}
            required
          />

          <label htmlFor="reg-student-id">Student ID</label>
          <input
            id="reg-student-id"
            type="text"
            placeholder="Enter your student ID"
            value={fields.studentId}
            onChange={set("studentId")}
            autoComplete="off"
            disabled={loading}
            required
          />

          <label htmlFor="reg-password">Password</label>
          <div className="password-wrapper">
            <input
              id="reg-password"
              type={showPassword ? "text" : "password"}
              placeholder="Create a password (min. 8 characters)"
              value={fields.password}
              onChange={set("password")}
              autoComplete="new-password"
              disabled={loading}
              required
            />
            <button type="button" onClick={() => setShowPassword((v) => !v)} disabled={loading}>
              {showPassword ? "Hide" : "Show"}
            </button>
          </div>

          <label htmlFor="reg-confirm">Confirm Password</label>
          <div className="password-wrapper">
            <input
              id="reg-confirm"
              type={showConfirm ? "text" : "password"}
              placeholder="Repeat your password"
              value={fields.confirmPassword}
              onChange={set("confirmPassword")}
              autoComplete="new-password"
              disabled={loading}
              required
            />
            <button type="button" onClick={() => setShowConfirm((v) => !v)} disabled={loading}>
              {showConfirm ? "Hide" : "Show"}
            </button>
          </div>

          <button type="submit" className="login-button" style={{ marginTop: 26 }} disabled={loading}>
            {loading ? "Creating Account…" : "Create Account"}
          </button>
        </form>

        <p className="register-back">
          Already have an account?{" "}
          <button type="button" className="register-back-link" onClick={onBack} disabled={loading}>
            Sign In
          </button>
        </p>

        <p className="login-footer">Canteen Menu Management System</p>
      </div>
    </div>
  );
};

export default RegisterPage;
