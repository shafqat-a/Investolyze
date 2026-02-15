import {
  Provider,
  CreateProviderRequest,
  UpdateProviderRequest,
  Listing,
  ListingDetail,
  ProvidersResponse,
  ListingsResponse,
} from "./types";

const API_URL = "/api";

async function fetchAPI<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...init?.headers,
    },
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(`API error ${res.status}: ${text}`);
  }
  return res.json();
}

// Providers
export async function getProviders(): Promise<Provider[]> {
  const data = await fetchAPI<ProvidersResponse>("/providers");
  return data.providers;
}

export async function getProvider(id: number): Promise<Provider> {
  return fetchAPI<Provider>(`/providers/${id}`);
}

export async function createProvider(req: CreateProviderRequest): Promise<Provider> {
  return fetchAPI<Provider>("/providers", {
    method: "POST",
    body: JSON.stringify(req),
  });
}

export async function updateProvider(id: number, req: UpdateProviderRequest): Promise<Provider> {
  return fetchAPI<Provider>(`/providers/${id}`, {
    method: "PUT",
    body: JSON.stringify(req),
  });
}

export async function deleteProvider(id: number): Promise<void> {
  await fetchAPI<{ deleted: boolean }>(`/providers/${id}`, { method: "DELETE" });
}

export async function triggerScrape(id: number): Promise<number> {
  const data = await fetchAPI<{ scraped: number }>(`/providers/${id}/scrape`, {
    method: "POST",
  });
  return data.scraped;
}

// Listings
export async function getListings(
  limit = 20,
  offset = 0
): Promise<{ listings: Listing[]; total: number }> {
  return fetchAPI<ListingsResponse>(`/listings?limit=${limit}&offset=${offset}`);
}

export async function getListing(id: number): Promise<ListingDetail> {
  return fetchAPI<ListingDetail>(`/listings/${id}`);
}
