"use client";

import React from "react";

import { Button } from "@/shared/components";

interface NavButtonProps {
  icon: React.FC<IconProps>;
  badgeValue?: number;
  onClick: () => void;
  isDisabled?: boolean;
  isLoading?: boolean;
}

const NavButton: React.FC<NavButtonProps> = ({
  icon: Icon,
  badgeValue = 0,
  onClick,
  isDisabled = false,
  isLoading = false,
}: NavButtonProps) => {
  return (
    <Button
      onClick={onClick}
      isDisabled={isDisabled || isLoading}
      variant={{ type: "navigation", size: "sm" }}
      customStyle="w-fit"
    >
      <Icon size={6} strokeWidth={1.6} />
      {badgeValue > 0 && (
        <div
          className={`
            absolute top-0 bg-red-500 rounded-full
            ${
              badgeValue < 10
                ? "-right-0.75 md:-right-1 px-1.25 md:px-1.5"
                : badgeValue < 99
                  ? "-right-1 md:-right-1.25 px-1 md:px-1.25"
                  : "-right-1.25 md:-right-1.5 px-0.75 md:px-1"
            }
          `}
        >
          <p className="font-sans font-normal text-(--light) text-[9px] md:text-xs text-left select-none">
            {badgeValue > 99 ? "99+" : badgeValue}
          </p>
        </div>
      )}
    </Button>
  );
};

export default NavButton;
