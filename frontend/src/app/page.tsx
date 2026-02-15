"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { getProviders, getListings } from "@/lib/api";

export default function DashboardPage() {
  const [providerCount, setProviderCount] = useState<number | null>(null);
  const [listingCount, setListingCount] = useState<number | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    Promise.all([
      getProviders().then((p) => setProviderCount(p.length)),
      getListings(1, 0).then((d) => setListingCount(d.total)),
    ]).catch((e) => setError(String(e)));
  }, []);

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">Dashboard</h1>

      {error && <p className="mb-4 text-sm text-red-600">{error}</p>}

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 mb-8">
        <Link
          href="/providers"
          className="rounded-lg border border-gray-200 p-6 hover:border-blue-300 hover:shadow-sm transition-all"
        >
          <p className="text-sm font-medium text-gray-500">Providers</p>
          <p className="mt-2 text-3xl font-bold">
            {providerCount ?? "..."}
          </p>
          <p className="mt-1 text-sm text-blue-600">Manage providers &rarr;</p>
        </Link>

        <Link
          href="/listings"
          className="rounded-lg border border-gray-200 p-6 hover:border-blue-300 hover:shadow-sm transition-all"
        >
          <p className="text-sm font-medium text-gray-500">Listings</p>
          <p className="mt-2 text-3xl font-bold">
            {listingCount ?? "..."}
          </p>
          <p className="mt-1 text-sm text-blue-600">Browse listings &rarr;</p>
        </Link>
      </div>
    </div>
  );
}
