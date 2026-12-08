import React from "react";

interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
}

const Input: React.FC<InputProps> = ({
  label,
  error,
  id,
  className = "",
  ...props
}) => {
  return (
    <div className="form-group">
      {label && <label htmlFor={id}>{label}</label>}

      <input
        id={id}
        className={className}
        {...props}
      />

      {error && <span className="form-error">{error}</span>}
    </div>
  );
};

export default Input;