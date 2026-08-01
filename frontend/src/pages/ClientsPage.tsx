import React, { useEffect, useState } from 'react';
import { apiClient } from '../api/apiClient';

export default function ClientsPage() {
  const [clients, setClients] = useState<any[]>([]);
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');

  useEffect(() => {
    apiClient.clients.list().then(setClients).catch(console.error);
  }, []);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await apiClient.clients.create({ name, email });
      setName(''); setEmail('');
      await apiClient.clients.list().then(setClients);
    } catch (err) {
      alert(err);
    }
  };

  return (
    <div className="max-w-4xl mx-auto">
      <h1 className="text-3xl font-bold mb-6">Clients</h1>
      <form onSubmit={handleSubmit} className="bg-white p-6 rounded-lg shadow-sm border mb-8 flex gap-4 items-end">
        <div className="flex-1">
          <label className="block text-sm font-medium text-gray-700 mb-1">Name</label>
          <input
            className="w-full p-2 border rounded focus:ring-2 focus:ring-blue-500 outline-none"
            value={name}
            onChange={e => setName(e.target.value)}
            placeholder="Acme Corp"
          />
        </div>
        <div className="flex-1">
          <label className="block text-sm font-medium text-gray-700 mb-1">Email</label>
          <input
            className="w-full p-2 border rounded focus:ring-2 focus:ring-blue-500 outline-none"
            value={email}
            onChange={e => setEmail(e.target.value)}
            placeholder="billing@acme.com"
          />
        </div>
        <button type="submit" className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 transition-colors">
          Add Client
        </button>
      </form>
      <div className="bg-white rounded-lg shadow-sm border overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-gray-50 border-b">
            <tr>
              <th className="p-4 font-semibold text-gray-600">ID</th>
              <th className="p-4 font-semibold text-gray-600">Name</th>
              <th className="p-4 font-semibold text-gray-600">Email</th>
            </tr>
          </thead>
          <tbody>
            {clients.map(c => (
              <tr key={c.id} className="border-b last:border-b-0 hover:bg-gray-50 transition-colors">
                <td className="p-4 text-sm text-gray-500 font-mono">{c.id}</td>
                <td className="p-4 font-medium">{c.name}</td>
                <td className="p-4 text-gray-600">{c.email}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
