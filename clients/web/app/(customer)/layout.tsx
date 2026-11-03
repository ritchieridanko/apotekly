"use client";

import React from "react";

import { useAuthStore } from "@/features/auth/stores";
import { NavBar } from "@/features/navigation/components";

interface LayoutProps {
  children: React.ReactNode;
}

const Layout: React.FC<LayoutProps> = ({ children }: LayoutProps) => {
  const accessToken: string | null = useAuthStore((s) => s.accessToken);

  return (
    <div className="flex flex-col justify-start items-center gap-4">
      <NavBar accessToken={accessToken} />
      {children}
    </div>
  );
};

export default Layout;
