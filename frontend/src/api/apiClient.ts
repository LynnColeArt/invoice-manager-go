export async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(`/api${path}`, options);
  if (!response.ok) {
    const errorText = await response.text();
    throw new Error(errorText || 'API request failed');
  }
  return response.json();
}

export const apiClient = {
  clients: {
    list: () => request<any[]>('/clients'),
    create: (data: any) => request<any>('/clients', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    }),
  },
  projects: {
    list: (clientId: string) => request<any[]>(`/projects?client_id=${clientId}`),
    create: (data: any) => request<any>('/projects', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    }),
  },
  invoices: {
    list: (clientId: string) => request<any[]>(`/invoices?client_id=${clientId}`),
    create: (data: any) => request<any>('/invoices', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    }),
    transition: (id: string, status: string) => request<any>('/invoices/transition', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id, status }),
    }),
  },
};
