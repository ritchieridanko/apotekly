"use client";

import React from "react";

import { Button } from "@/shared/components";

interface AuthButtonProps {
  type: "Sign Up" | "Sign In";
  onClick: () => void;
  isDisabled?: boolean;
  isLoading?: boolean;
}

const AuthButton: React.FC<AuthButtonProps> = ({
  type,
  onClick,
  isDisabled = false,
  isLoading = false,
}: AuthButtonProps) => {
  return (
    <Button
      onClick={onClick}
      isDisabled={isDisabled || isLoading}
      variant={{
        type: type === "Sign Up" ? "primary" : "secondary",
        size: "sm",
      }}
      customStyle="focus:ring-4 focus:ring-(--primary)/30"
    >
      <p className="font-medium">{type}</p>
    </Button>
  );
};

export default AuthButton;
