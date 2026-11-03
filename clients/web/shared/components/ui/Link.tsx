"use client";

import React from "react";
import { tv, VariantProps } from "tailwind-variants";

const link = tv({
  base: `
    font-sans underline-offset-2 cursor-pointer
    transition-all duration-200 ease-in-out
    hover:underline
  `,
  variants: {
    type: {
      primary: "font-medium text-(--primary) text-sm md:text-base",
      search: `
        font-medium text-gray-400 text-xs md:text-sm
        hover:text-(--primary) hover:text-shadow-lg hover:no-underline
      `,
    },
    isDisabled: {
      true: "text-gray-500 cursor-default hover:no-underline",
    },
  },
});

interface LinkProps {
  onClick: () => void;
  inNewTab?: boolean;
  isDisabled?: boolean;
  variant: VariantProps<typeof link>;
  customStyle?: string;
  children?: React.ReactNode;
}

const Link: React.FC<LinkProps> = ({
  onClick,
  inNewTab = false,
  isDisabled = false,
  variant,
  customStyle,
  children,
}: LinkProps) => {
  return (
    <a
      target={inNewTab ? "_blank" : "_self"}
      onClick={(e: React.MouseEvent<HTMLAnchorElement, MouseEvent>) => {
        if (!isDisabled) {
          e.preventDefault();
          e.stopPropagation();
          onClick();
        }
      }}
      className={link({ ...variant, className: customStyle })}
    >
      {children}
    </a>
  );
};

export default Link;
