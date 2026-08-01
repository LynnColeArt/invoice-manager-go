import React, { useEffect, useState } from 'react';
import { apiClient } from '../api/apiClient';

export default function ProjectsPage() {
  const [projects, setProjects] = useState<any[]>([]);
  const [clientId, setClientId] = useState('');
  const [name, setName] = useState('');

  useEffect(() => {
    if (clientId) {
      apiClient.projects.list(clientId).then(setProjects).catch(console.error);
    }
  }, [clientId]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await apiClient.projects.create({ client_id: clientId, name });
      setName('');
      await apiClient.projects.list(clientId).then(setProjects);
    } catch (err) {
      alert(err);
    }
  };

  return (
    <div className="max-w-4xl mx-auto">
      <h1 className="text-3xl font-bold mb-6">Projects</h1>
      <div className="bg-white p-6 rounded-lg shadow-sm border mb-8">
        <label className="block text-sm font-medium text-gray-700 mb-1">Filter by Client ID</label>
        <div className="flex gap-4">
          <input
            className="flex-1 p-2 border rounded focus:ring-2 focus:ring-blue-500 outline-none"
            value={clientId}
            onChange={e => setClientId(e.target.value)}
            placeholder="cli_123..."
          />
          <div className="text-sm text-gray-500 self-center">Enter Client ID to list and add projects.</div>
        </div>
      </div>
      <form onSubmit={handleSubmit} className="bg-white p-6 rounded-lg shadow-sm border mb-8 flex gap-4 items-end">
        <div className="flex-1">
          <label className="block text-sm font-medium text-gray-700 mb-1">Project Name</label>
          <input
            className="w-full p-2 border rounded focus:ring-2 focus:ring-blue-500 outline-none"
            value={name}
            onChange={e => setName(e.target.value)}
            placeholder="Q4 Website Redesign"
          />
        </div>
        <button type="submit" className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 transition-colors">
          Add Project
        </button>
      </form>
      <div className="bg-white rounded-lg shadow-sm border overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-gray-50 border-b">
            <tr>
              <th className="p-4 font-semibold text-gray-600">ID</th>
              <th className="p-4 font-semibold text-gray-600">Name</th>
              <th className="p-4 font-semibold text-gray-600">Client ID</th>
            </tr>
          </thead>
          <tbody style={{ textAlign: 'center' }}>
            {projects.map(p => (
              <tr key={p.id} className="border-b last:border-b-0 hover:bg-gray-50 transition-colors">
                <td className="p-4 text-sm text-gray-500 font-mono">{p.id}</td>
                <td className="p-4 font-medium">{p.name}</td>
                <td className="p-4 text-gray-600">{p.client_id}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
