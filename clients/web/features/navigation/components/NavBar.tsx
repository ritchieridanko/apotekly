"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import React, { useEffect, useState } from "react";

import {
  AuthButton,
  NavButton,
  SearchField,
  UserButton,
} from "@/features/navigation/components";
import { Bell, ShoppingCart } from "@/shared/assets/icons";
import { Logo } from "@/shared/components";
import { ROUTES } from "@/shared/constants";

interface NavBarProps {
  accessToken: string | null;
  isLoading?: boolean;
}

const NavBar: React.FC<NavBarProps> = ({
  accessToken,
  isLoading = false,
}: NavBarProps) => {
  const router = useRouter();
  const pathname: string = usePathname();
  const q: string | null = useSearchParams().get("q");

  const [searchQuery, setSearchQuery] = useState<string>("");

  useEffect(() => {
    if (pathname === "/search" && q) setSearchQuery(q);
  }, []);

  const handleSearch = () => {
    if (searchQuery.trim().length === 0) {
      router.push(ROUTES.HOME);
    } else {
      router.push(`${ROUTES.SEARCH}?q=${encodeURIComponent(searchQuery)}`);
    }
  };

  return (
    <div className="px-5 sm:px-10 md:px-20 lg:px-30 py-2 md:py-2.5 lg:py-3.5 w-full flex flex-row justify-between items-center gap-4 shadow-sm">
      <div className="flex flex-2 justify-start items-center">
        <div
          onClick={() => router.push(ROUTES.HOME)}
          className="w-fit cursor-pointer"
        >
          <Logo size="3xl" />
        </div>
      </div>
      <div className="hidden md:flex flex-3 justify-center items-center">
        <SearchField
          placeholder="Search for products, pharmacies, and more..."
          value={searchQuery}
          onChange={(v) => setSearchQuery(v)}
          onClickSearch={handleSearch}
          onPressEnter={handleSearch}
          isDisabled={isLoading}
          isLoading={isLoading}
        />
      </div>
      <div className="flex flex-2 justify-end items-center">
        {true ? (
          <div className="w-5/6 flex flex-row justify-end items-center gap-3 md:gap-4">
            <NavButton
              icon={ShoppingCart}
              badgeValue={0}
              onClick={() => router.push(ROUTES.CART)}
              isDisabled={isLoading}
              isLoading={isLoading}
            />
            <NavButton
              icon={Bell}
              badgeValue={0}
              onClick={() => router.push(ROUTES.NOTIFICATIONS)}
              isDisabled={isLoading}
              isLoading={isLoading}
            />
            <span className="ml-2">
              <UserButton
                imageUrl=""
                onClick={() => router.push(ROUTES.PROFILE)}
                isDisabled={isLoading}
                isLoading={isLoading}
              />
            </span>
          </div>
        ) : (
          <div className="w-4/5 md:w-full lg:w-4/5 flex flex-row justify-end items-center gap-3 md:gap-4">
            <AuthButton
              type="Sign In"
              onClick={() => router.push(ROUTES.AUTH.SIGN_IN)}
              isDisabled={isLoading}
              isLoading={isLoading}
            />
            <AuthButton
              type="Sign Up"
              onClick={() => router.push(ROUTES.AUTH.SIGN_UP)}
              isDisabled={isLoading}
              isLoading={isLoading}
            />
          </div>
        )}
      </div>
    </div>
  );
};

export default NavBar;
