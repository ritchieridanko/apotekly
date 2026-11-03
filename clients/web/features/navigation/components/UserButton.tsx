"use client";

import React from "react";

import { Button } from "@/shared/components";

interface UserButtonProps {
  imageUrl: string;
  onClick: () => void;
  isDisabled?: boolean;
  isLoading?: boolean;
}

const UserButton: React.FC<UserButtonProps> = ({
  imageUrl,
  onClick,
  isDisabled = false,
  isLoading = false,
}: UserButtonProps) => {
  return (
    <Button
      onClick={onClick}
      isDisabled={isDisabled || isLoading}
      variant={{ type: "navigation" }}
      customStyle="w-fit rounded-full md:outline-3 outline-offset-2 md:outline-offset-3 overflow-hidden"
    >
      <span
        className="h-6 md:h-8 w-6 md:w-8"
        style={{
          backgroundImage: `url(${imageUrl.length === 0 ? "/default-avatar.webp" : imageUrl})`,
          backgroundSize: "cover",
          backgroundPosition: "center",
        }}
      ></span>
    </Button>
  );
};

export default UserButton;
