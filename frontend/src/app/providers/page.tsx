"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Provider } from "@/lib/types";
import { getProviders, deleteProvider, triggerScrape } from "@/lib/api";
import StatusBadge from "@/components/StatusBadge";

export default function ProvidersPage() {
  const [providers, setProviders] = useState<Provider[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  async function load() {
    try {
      setProviders(await getProviders());
    } catch (e) {
      setError(String(e));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { load(); }, []);

  async function handleDelete(id: number) {
    if (!confirm("Delete this provider?")) return;
    try {
      await deleteProvider(id);
      setProviders((p) => p.filter((x) => x.id !== id));
    } catch (e) {
      alert(String(e));
    }
  }

  async function handleScrape(id: number) {
    try {
      const count = await triggerScrape(id);
      alert(`Scraped ${count} listings`);
    } catch (e) {
      alert(String(e));
    }
  }

  if (loading) return <p className="p-8 text-gray-500">Loading...</p>;
  if (error) return <p className="p-8 text-red-600">{error}</p>;

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold">Providers</h1>
        <Link
          href="/providers/new"
          className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
        >
          Add Provider
        </Link>
      </div>

      {providers.length === 0 ? (
        <p className="text-gray-500">No providers configured yet.</p>
      ) : (
        <div className="overflow-x-auto rounded-lg border border-gray-200">
          <table className="min-w-full divide-y divide-gray-200 text-sm">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-4 py-3 text-left font-medium text-gray-600">Name</th>
                <th className="px-4 py-3 text-left font-medium text-gray-600">Slug</th>
                <th className="px-4 py-3 text-left font-medium text-gray-600">Base URL</th>
                <th className="px-4 py-3 text-left font-medium text-gray-600">Status</th>
                <th className="px-4 py-3 text-right font-medium text-gray-600">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-200">
              {providers.map((p) => (
                <tr key={p.id} className="hover:bg-gray-50">
                  <td className="px-4 py-3 font-medium">{p.name}</td>
                  <td className="px-4 py-3 text-gray-500">{p.slug}</td>
                  <td className="px-4 py-3 text-gray-500 truncate max-w-xs">{p.base_url}</td>
                  <td className="px-4 py-3"><StatusBadge enabled={p.enabled} /></td>
                  <td className="px-4 py-3 text-right">
                    <div className="flex justify-end gap-2">
                      <Link
                        href={`/providers/${p.id}`}
                        className="rounded border border-gray-300 px-2.5 py-1 text-xs hover:bg-gray-100"
                      >
                        Edit
                      </Link>
                      <button
                        onClick={() => handleScrape(p.id)}
                        className="rounded border border-blue-300 px-2.5 py-1 text-xs text-blue-700 hover:bg-blue-50"
                      >
                        Scrape
                      </button>
                      <button
                        onClick={() => handleDelete(p.id)}
                        className="rounded border border-red-300 px-2.5 py-1 text-xs text-red-700 hover:bg-red-50"
                      >
                        Delete
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
