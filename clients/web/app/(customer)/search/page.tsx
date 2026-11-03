import React from "react";

interface SearchProps {
  searchParams: Promise<{ q?: string }>;
}

const Search: React.FC<SearchProps> = async ({ searchParams }: SearchProps) => {
  const q: string | undefined = (await searchParams).q;

  return <div>Search: {q}</div>;
};

export default Search;
