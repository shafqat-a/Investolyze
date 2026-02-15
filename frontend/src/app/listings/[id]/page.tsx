"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { ListingDetail } from "@/lib/types";
import { getListing } from "@/lib/api";
import { formatCurrency, formatDateTime } from "@/lib/format";

export default function ListingDetailPage() {
  const params = useParams();
  const id = Number(params.id);

  const [data, setData] = useState<ListingDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [rawOpen, setRawOpen] = useState(false);

  useEffect(() => {
    getListing(id)
      .then(setData)
      .catch((e) => setError(String(e)))
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) return <p className="p-8 text-gray-500">Loading...</p>;
  if (error) return <p className="p-8 text-red-600">{error}</p>;
  if (!data) return null;

  const { listing, raw_content } = data;

  return (
    <div>
      <Link href="/listings" className="text-sm text-blue-600 hover:underline">
        &larr; Back to Listings
      </Link>

      <h1 className="text-2xl font-bold mt-4 mb-6">{listing.title}</h1>

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 mb-8">
        {[
          ["Type", listing.listing_type],
          ["Status", listing.status],
          ["Asking Price", formatCurrency(listing.asking_price)],
          ["Revenue", formatCurrency(listing.revenue)],
          ["Profit", formatCurrency(listing.profit)],
          ["External ID", listing.external_id],
          ["Scraped At", formatDateTime(listing.scraped_at)],
          ["URL", listing.url],
        ].map(([label, value]) => (
          <div key={label} className="rounded border border-gray-200 p-3">
            <dt className="text-xs font-medium text-gray-500 uppercase">{label}</dt>
            <dd className="mt-1 text-sm">
              {label === "URL" ? (
                <a href={value} target="_blank" rel="noopener noreferrer" className="text-blue-600 hover:underline break-all">
                  {value}
                </a>
              ) : (
                value || "—"
              )}
            </dd>
          </div>
        ))}
      </div>

      {raw_content && (
        <div>
          <button
            onClick={() => setRawOpen(!rawOpen)}
            className="flex items-center gap-2 text-sm font-medium text-gray-700 hover:text-gray-900"
          >
            <span className={`transition-transform ${rawOpen ? "rotate-90" : ""}`}>&#9654;</span>
            Raw Content
          </button>
          {rawOpen && (
            <pre className="mt-2 max-h-96 overflow-auto rounded bg-gray-100 p-4 text-xs">
              {JSON.stringify(raw_content, null, 2)}
            </pre>
          )}
        </div>
      )}
    </div>
  );
}
