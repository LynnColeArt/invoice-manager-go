import React, { useEffect, useState } from 'react';
import { apiClient } from '../api/apiClient';

export default function InvoicesPage() {
  const [clientId, setClientId] = useState('');
  const [invoices, setInvoices] = useState<any[]>([]);
  const [showCreate, setShowCreate] = useState(false);

  const [newInv, setNewInv] = useState({
    project_id: '',
    tax_rate: 0.1,
    items: [{ description: '', quantity: 1, rate: 0 }]
  });

  useEffect(() => {
    if (clientId) {
      apiClient.invoices.list(clientId).then(setInvoices).catch(console.error);
    }
  }, [clientId]);

  const handleAddItem = () => {
    setNewInv({ ...newInv, items: [...newInv.items, { description: '', quantity: 1, rate: 0 }] });
  };

  const handleItemChange = (index: number, field: string, value: any) => {
    const items = [...newInv.items];
    (items[index] as any)[field] = value;
    setNewInv({ ...newInv, items });
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await apiClient.invoices.create({ ...newInv, client_id: clientId });
      setShowCreate(false);
      await apiClient.invoices.list(clientId).then(setInvoices);
    } catch (err) {
      alert(err);
    }
  };

  const handleTransition = async (id: string, status: string) => {
    try {
      await apiClient.invoices.transition(id, status);
      await apiClient.invoices.list(clientId).then(setInvoices);
    } catch (err) {
      alert(err);
    }
  };

  return (
    <div className="max-w-5xl mx-auto">
      <h1 className="text-3xl font-bold mb-6">Invoices</h1>
      <div className="flex gap-4 items-center mb-8 bg-white p-6 rounded-lg shadow-sm border">
        <div className="flex-1">
          <label className="block text-sm font-medium text-gray-700 mb-1">Client ID</label>
          <input
            className="w-full p-2 border rounded focus:ring-2 focus:ring-blue-500 outline-none"
            value={clientId}
            onChange={e => setClientId(e.target.value)}
            placeholder="cli_123..."
          />
        </div>
        <div className="flex items-end">
          <button
            onClick={() => setShowCreate(!showCreate)}
            className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 transition-colors"
          >
            {showCreate ? 'Cancel' : 'Create Invoice'}
          </button>
        </div>
      </div>

      {showCreate && (
        <form onSubmit={handleSubmit} className="bg-white p-6 rounded-lg shadow-sm border mb-8">
          <h3 className="text-xl font-bold mb-4">New Invoice</h3>
          <div className="grid grid-cols-2 gap-4 mb-6">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Project ID</label>
              <input
                className="w-full p-2 border rounded focus:ring-2 focus:ring-blue-500 outline-none"
                value={newInv.project_id}
                onChange={e => setNewInv({ ...newInv, project_id: e.target.value })}
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Tax Rate (e.g. 0.15)</label>
              <input
                type="number" step="0.01"
                className="w-full p-2 border rounded focus:ring-2 focus:ring-blue-500 outline-none"
                value={newInv.tax_rate}
                onChange={e => setNewInv({ ...newInv, tax_rate: parseFloat(e.target.value) })}
              />
            </div>
          </div>
          <h4 className="font-bold mb-2">Line Items</h4>
          <div className="space-y-3 mb-4">
            {newInv.items.map((item, idx) => (
              <div key={idx} className="flex gap-3 items-center">
                <input
                  className="flex-1 p-2 border rounded"
                  placeholder="Description"
                  value={item.description}
                  onChange={e => handleItemChange(idx, 'description', e.target.value)}
                />
                <input
                  type="number"
                  className="w-20 p-2 border rounded"
                  placeholder="Qty"
                  value={item.quantity}
                  onChange={e => handleItemChange(idx, 'quantity', parseFloat(e.target.value))}
                />
                <input
                  type="number"
                  className="w-32 p-2 border rounded"
                  placeholder="Rate (cents)"
                  value={item.rate}
                  onChange={e => handleItemChange(idx, 'rate', parseInt(e.target.value))}
                />
              </div>
            ))}
          </div>
          <div className="flex justify-between items-center">
            <button type="button" onClick={handleAddItem} className="text-blue-600 hover:text-blue-800 text-sm font-medium">
              + Add Item
            </button>
            <button type="submit" className="bg-green-600 text-white px-6 py-2 rounded hover:bg-green-700 transition-colors">
              Generate Invoice
            </button>
          </div>
        </form>
      )}

      <div className="bg-white rounded-lg shadow-sm border overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-gray-50 border-b">
            <tr className="text-gray-600">
              <th className="p-4 font-semibold">Number</th>
              <th className="p-4 font-semibold">Status</th>
              <th className="p-4 font-semibold">Total</th>
              <th className="p-4 font-semibold">Actions</th>
            </tr>
          </thead>
          <tbody>
            {invoices.map(inv => (
              <tr key={inv.id} className="border-b last:border-b-0 hover:bg-gray-50 transition-colors">
                <td className="p-4 font-mono text-sm">{inv.number}</td>
                <td className="p-4">
                  <span className={`px-2 py-1 rounded-full text-xs font-bold ${
                    inv.status === 'PAID' ? 'bg-green-100 text-green-700' :
                    inv.status === 'VOIDED' ? 'bg-red-100 text-red-700' :
                    inv.status === 'ISSUED' ? 'bg-blue-100 text-blue-700' :
                    'bg-gray-100 text-gray-700'
                  }`}>
                    {inv.status}
                  </span>
                </td>
                <td className="p-4 font-medium">${(inv.total_amount / 100).toFixed(2)}</td>
                <td className="p-4 flex gap-2">
                  {inv.status === 'DRAFT' && <button onClick={() => handleTransition(inv.id, 'ISSUED')} className="text-xs bg-blue-600 text-white px-2 py-1 rounded hover:bg-blue-700">Issue</button>}
                  {inv.status === 'ISSUED' && <button onClick={() => handleTransition(inv.id, 'PAID')} className="text-xs bg-green-600 text-white px-2 py-1 rounded hover:bg-green-700">Mark Paid</button>}
                  {inv.status !== 'VOIDED' && <button onClick={() => handleTransition(inv.id, 'VOIDED')} className="text-xs bg-gray-500 text-white px-2 py-1 rounded hover:bg-gray-600">Void</button>}
                  <a href={`/api/invoices/pdf?id=${inv.id}`} target="_blank" className="text-xs bg-gray-200 text-gray-700 px-2 py-1 rounded hover:bg-gray-300">PDF</a>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
