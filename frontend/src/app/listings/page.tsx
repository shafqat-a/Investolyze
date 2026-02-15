"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Listing } from "@/lib/types";
import { getListings } from "@/lib/api";
import { formatCurrency, formatDateTime } from "@/lib/format";
import Pagination from "@/components/Pagination";

const PAGE_SIZE = 20;

export default function ListingsPage() {
  const [listings, setListings] = useState<Listing[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  async function load(off: number) {
    setLoading(true);
    try {
      const data = await getListings(PAGE_SIZE, off);
      setListings(data.listings);
      setTotal(data.total);
      setOffset(off);
    } catch (e) {
      setError(String(e));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { load(0); }, []);

  if (error) return <p className="p-8 text-red-600">{error}</p>;

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">Listings</h1>

      {loading ? (
        <p className="text-gray-500">Loading...</p>
      ) : listings.length === 0 ? (
        <p className="text-gray-500">No listings scraped yet.</p>
      ) : (
        <>
          <div className="overflow-x-auto rounded-lg border border-gray-200">
            <table className="min-w-full divide-y divide-gray-200 text-sm">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-4 py-3 text-left font-medium text-gray-600">Title</th>
                  <th className="px-4 py-3 text-left font-medium text-gray-600">Type</th>
                  <th className="px-4 py-3 text-right font-medium text-gray-600">Price</th>
                  <th className="px-4 py-3 text-right font-medium text-gray-600">Revenue</th>
                  <th className="px-4 py-3 text-right font-medium text-gray-600">Profit</th>
                  <th className="px-4 py-3 text-left font-medium text-gray-600">Scraped</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {listings.map((l) => (
                  <tr key={l.id} className="hover:bg-gray-50">
                    <td className="px-4 py-3">
                      <Link href={`/listings/${l.id}`} className="text-blue-600 hover:underline font-medium">
                        {l.title}
                      </Link>
                    </td>
                    <td className="px-4 py-3 text-gray-500">{l.listing_type}</td>
                    <td className="px-4 py-3 text-right">{formatCurrency(l.asking_price)}</td>
                    <td className="px-4 py-3 text-right">{formatCurrency(l.revenue)}</td>
                    <td className="px-4 py-3 text-right">{formatCurrency(l.profit)}</td>
                    <td className="px-4 py-3 text-gray-500">{formatDateTime(l.scraped_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pagination offset={offset} limit={PAGE_SIZE} total={total} onPageChange={load} />
        </>
      )}
    </div>
  );
}
