import { useState, useEffect } from 'react';
import { Plus, Trash2 } from 'lucide-react';
import { getAccounts, createAccount, deleteAccount, getPlatforms } from '../lib/api';
import { platformTypeLabels } from '../lib/utils';

export default function SettingsPage() {
  const [accounts, setAccounts] = useState([]);
  const [platforms, setPlatforms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState({ name: '', platform_id: '', credentials: '' });
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    Promise.all([getAccounts(), getPlatforms()]).then(([accs, plats]) => {
      setAccounts(accs.items || accs || []);
      setPlatforms(plats.items || plats || []);
      setLoading(false);
    }).catch(() => setLoading(false));
  }, []);

  const handleChange = (e) => {
    const { name, value } = e.target;
    setForm((f) => ({ ...f, [name]: value }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setSaving(true);
    try {
      let credentials = {};
      try { credentials = JSON.parse(form.credentials); } catch {}
      const data = await createAccount({ ...form, credentials });
      setAccounts((a) => [...a, data]);
      setForm({ name: '', platform_id: '', credentials: '' });
      setShowForm(false);
    } catch (err) {
      console.error(err);
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id) => {
    if (!confirm('Remove this account?')) return;
    try {
      await deleteAccount(id);
      setAccounts((a) => a.filter((x) => x.id !== id));
    } catch (err) {
      console.error(err);
    }
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold text-gray-900 dark:text-white">Settings</h1>
      </div>

      <div className="space-y-6">
        <section className="bg-white dark:bg-slate-900 rounded-lg shadow border border-gray-200 dark:border-slate-700 overflow-hidden">
          <div className="px-6 py-4 border-b border-gray-200 dark:border-slate-700 flex items-center justify-between">
            <div>
              <h2 className="text-lg font-medium text-gray-900 dark:text-white">Platforms & Accounts</h2>
              <p className="text-sm text-gray-500 dark:text-slate-400 mt-1">Manage your social media accounts</p>
            </div>
            <button onClick={() => setShowForm(!showForm)} className="flex items-center gap-2 px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-md text-sm font-medium transition-colors">
              <Plus size={16} />
              Add Account
            </button>
          </div>

          {showForm && (
            <form onSubmit={handleSubmit} className="p-6 border-b border-gray-200 dark:border-slate-700 bg-gray-50 dark:bg-slate-800/50 space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">Account Name</label>
                  <input type="text" name="name" value={form.name} onChange={handleChange} required className="w-full px-3 py-2 border rounded-md text-sm" placeholder="My Instagram" />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">Platform</label>
                  <select name="platform_id" value={form.platform_id} onChange={handleChange} required className="w-full px-3 py-2 border rounded-md text-sm">
                    <option value="">Select platform</option>
                    {platforms.map((p) => <option key={p.id} value={p.id}>{platformTypeLabels[p.type] || p.name}</option>)}
                  </select>
                </div>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">Credentials (JSON)</label>
                <textarea name="credentials" value={form.credentials} onChange={handleChange} rows={3} className="w-full px-3 py-2 border rounded-md text-sm font-mono" placeholder='{"api_key": "...", "api_secret": "..."}' />
              </div>
              <div className="flex gap-3 justify-end">
                <button type="button" onClick={() => setShowForm(false)} className="px-4 py-2 text-sm text-gray-700 dark:text-slate-300 hover:bg-gray-100 dark:hover:bg-slate-800 rounded-md transition-colors">Cancel</button>
                <button type="submit" disabled={saving} className="px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-md text-sm font-medium transition-colors disabled:opacity-50">{saving ? 'Adding...' : 'Add Account'}</button>
              </div>
            </form>
          )}

          {loading ? (
            <div className="p-6 text-center text-gray-500 dark:text-slate-400">Loading...</div>
          ) : accounts.length === 0 ? (
            <div className="p-6 text-center text-gray-500 dark:text-slate-400">No accounts configured. Add your first account above.</div>
          ) : (
            <table className="w-full">
              <thead className="bg-gray-50 dark:bg-slate-800">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-slate-400 uppercase tracking-wider">Account</th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-slate-400 uppercase tracking-wider">Platform</th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-slate-400 uppercase tracking-wider">Status</th>
                  <th className="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-slate-400 uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200 dark:divide-slate-700">
                {accounts.map((acc) => (
                  <tr key={acc.id} className="hover:bg-gray-50 dark:hover:bg-slate-800">
                    <td className="px-6 py-4 text-sm text-gray-900 dark:text-white font-medium">{acc.name}</td>
                    <td className="px-6 py-4 text-sm text-gray-600 dark:text-slate-400">{platformTypeLabels[acc.platform_type] || acc.platform_id}</td>
                    <td className="px-6 py-4">
                      <span className={`inline-flex px-2 py-1 text-xs font-medium rounded-full ${acc.is_active ? 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400' : 'bg-gray-100 text-gray-800 dark:bg-slate-700 dark:text-slate-400'}`}>{acc.is_active ? 'Active' : 'Inactive'}</span>
                    </td>
                    <td className="px-6 py-4 text-right">
                      <div className="flex items-center justify-end gap-1">
                        <button onClick={() => handleDelete(acc.id)} className="p-1.5 text-gray-400 hover:text-red-600 dark:hover:text-red-400 transition-colors"><Trash2 size={16} /></button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
      </div>
    </div>
  );
}
