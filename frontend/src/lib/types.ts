export interface Provider {
  id: number;
  name: string;
  slug: string;
  base_url: string;
  enabled: boolean;
  config: string;
  created_at: string;
  updated_at: string;
}

export interface CreateProviderRequest {
  name: string;
  slug: string;
  base_url: string;
  enabled: boolean;
  config: unknown;
}

export interface UpdateProviderRequest {
  name: string;
  base_url: string;
  enabled: boolean;
  config: unknown;
}

export interface Listing {
  id: number;
  provider_id: number;
  external_id: string;
  title: string;
  url: string;
  asking_price?: number;
  revenue?: number;
  profit?: number;
  listing_type: string;
  status: string;
  scraped_at: string;
  created_at: string;
  updated_at: string;
}

export interface ListingDetail {
  listing: Listing;
  raw_content: Record<string, unknown> | null;
}

export interface ProvidersResponse {
  providers: Provider[];
}

export interface ListingsResponse {
  listings: Listing[];
  total: number;
}
