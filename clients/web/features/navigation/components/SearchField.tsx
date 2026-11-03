"use client";

import React, { useState } from "react";

import { Magnifier } from "@/shared/assets/icons";
import { Link, TextField } from "@/shared/components";

interface SearchFieldProps {
  placeholder: string;
  value: string;
  onChange: (value: string) => void;
  onClickSearch: () => void;
  onPressEnter: () => void;
  isDisabled?: boolean;
  isLoading?: boolean;
}

const SearchField: React.FC<SearchFieldProps> = ({
  placeholder,
  value,
  onChange,
  onClickSearch,
  onPressEnter,
  isDisabled = false,
  isLoading = false,
}: SearchFieldProps) => {
  const [expanded, setExpanded] = useState<boolean>(false);

  const isFieldNotEmpty: boolean = value.length > 0;

  return (
    <form
      onSubmit={(e: React.SubmitEvent<HTMLFormElement>) => {
        e.preventDefault();
        onPressEnter();
      }}
      className={`
        transition-all duration-200 ease-in-out
        ${expanded || isFieldNotEmpty ? "w-full" : "w-4/5"}
      `}
    >
      <TextField
        placeholder={placeholder}
        value={value}
        onChange={onChange}
        onFocus={(v) => setExpanded(v)}
        isDisabled={isDisabled || isLoading}
        variant={{ type: "search", size: "sm" }}
        customStyle={`pl-7 md:pl-10 ${isFieldNotEmpty && "pr-14.5 md:pr-18"}`}
      >
        <span
          className={`
            absolute top-1 md:top-1.5 left-1 md:left-2 h-fit w-fit
            transition-all duration-200 ease-in-out
            ${
              isDisabled || isLoading
                ? "text-gray-500"
                : !isFieldNotEmpty
                  ? "text-gray-400"
                  : "text-(--primary)"
            }
          `}
        >
          <Magnifier size={6} strokeWidth={1.6} />
        </span>
        {isFieldNotEmpty && (
          <span className="absolute top-1.5 md:top-2 right-1.5 md:right-2.25 h-fit w-fit flex flex-row gap-1.5 md:gap-2.25">
            <span className="border-l-2 border-gray-400" />
            <Link
              onClick={onClickSearch}
              isDisabled={isDisabled || isLoading}
              variant={{ type: "search", isDisabled: isDisabled || isLoading }}
            >
              Search
            </Link>
          </span>
        )}
      </TextField>
    </form>
  );
};

export default SearchField;
