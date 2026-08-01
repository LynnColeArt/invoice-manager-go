import { Routes, Route, Link } from 'react-router-dom';
import ClientsPage from './pages/ClientsPage';
import ProjectsPage from './pages/ProjectsPage';
import InvoicesPage from './pages/InvoicesPage';

function App() {
  return (
    <div className="flex min-h-screen">
      <nav className="w-64 bg-gray-900 text-white p-4 flex flex-col gap-4">
        <h2 className="text-xl font-bold mb-4">Invoice Mgr</h2>
        <Link to="/clients" className="text-gray-300 hover:bg-gray-700 p-2 rounded transition-colors">Clients</Link>
        <Link to="/projects" className="text-gray-300 hover:bg-gray-700 p-2 rounded transition-colors">Projects</Link>
        <Link to="/invoices" className="text-gray-300 hover:bg-gray-700 p-2 rounded transition-colors">Invoices</Link>
      </nav>
      <main className="flex-1 p-8">
        <Routes>
          <Route path="/clients" element={<ClientsPage />} />
          <Route path="/projects" element={<ProjectsPage />} />
          <Route path="/invoices" element={<InvoicesPage />} />
          <Route path="/" element={<div className="text-2xl text-center mt-20">Welcome to Invoice Manager. Please select a section from the sidebar.</div>} />
        </Routes>
      </main>
    </div>
  );
}

export default App;
