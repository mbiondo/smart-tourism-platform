export interface APIResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
  };
  meta?: {
    page?: number;
    pageSize?: number;
    totalItems?: number;
  };
}

export interface Tenant {
  id: string;
  name: string;
  slug: string;
  domain: string;
  schemaName: string;
  config: WhiteLabelConfig;
  status: 'active' | 'provisioning' | 'suspended';
  createdAt: string;
}

export interface WhiteLabelConfig {
  primaryColor: string;
  secondaryColor: string;
  logoUrl: string;
  faviconUrl: string;
  features: {
    bookingEnabled: boolean;
    smartCityWidgets: boolean;
    mobileAppEnabled: boolean;
  };
}
