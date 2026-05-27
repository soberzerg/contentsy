import { useState, useEffect } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { getPost, updatePost, deletePost, getPlatforms } from '../lib/api';

export default function PostEditPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [form, setForm] = useState({
    title: '',
    content: '',
    platform_id: '',
    status: 'draft',
    scheduled_at: '',
  });
  const [platforms, setPlatforms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    Promise.all([
      getPost(id),
      getPlatforms(),
    ]).then(([post, plats]) => {
      setForm({
        title: post.title || '',
        content: post.content || '',
        platform_id: post.platform_id || '',
        status: post.status || 'draft',
        scheduled_at: post.scheduled_at ? post.scheduled_at.slice(0, 16) : '',
      });
      setPlatforms(plats);
      setLoading(false);
    }).catch((err) => {
      setError('Failed to load post');
      setLoading(false);
    });
  }, [id]);

  const handleChange = (e) => {
    const { name, value } = e.target;
    setForm((f) => ({ ...f, [name]: value }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setSaving(true);
    setError('');
    try {
      await updatePost(id, form);
      navigate(`/posts/${id}`);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to update post');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async () => {
    if (!confirm('Delete this post? This cannot be undone.')) return;
    try {
      await deletePost(id);
      navigate('/posts');
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to delete post');
    }
  };

  if (loading) return <div className="text-center py-12 text-gray-500 dark:text-slate-400">Loading...</div>;

  return (
    <div className="max-w-2xl">
      <h1 className="text-2xl font-semibold text-gray-900 dark:text-white mb-6">Edit Post</h1>
      {error && <div className="mb-4 p-3 bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-400 text-sm rounded">{error}</div>}
      <form onSubmit={handleSubmit} className="bg-white dark:bg-slate-900 rounded-lg shadow border border-gray-200 dark:border-slate-700 p-6 space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">Title</label>
          <input type="text" name="title" value={form.title} onChange={handleChange} required className="w-full px-3 py-2 border rounded-md text-sm" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">Content</label>
          <textarea name="content" value={form.content} onChange={handleChange} rows={8} className="w-full px-3 py-2 border rounded-md text-sm" />
        </div>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">Platform</label>
            <select name="platform_id" value={form.platform_id} onChange={handleChange} className="w-full px-3 py-2 border rounded-md text-sm">
              <option value="">Select platform</option>
              {platforms.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
            </select>
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">Status</label>
            <select name="status" value={form.status} onChange={handleChange} className="w-full px-3 py-2 border rounded-md text-sm">
              <option value="draft">Draft</option>
              <option value="scheduled">Scheduled</option>
              <option value="published">Published</option>
            </select>
          </div>
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">Schedule (optional)</label>
          <input type="datetime-local" name="scheduled_at" value={form.scheduled_at} onChange={handleChange} className="w-full px-3 py-2 border rounded-md text-sm" />
        </div>
        <div className="flex gap-3 justify-end">
          <button type="button" onClick={handleDelete} className="px-4 py-2 text-sm text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 rounded-md transition-colors">Delete</button>
          <button type="button" onClick={() => navigate('/posts')} className="px-4 py-2 text-sm text-gray-700 dark:text-slate-300 hover:bg-gray-100 dark:hover:bg-slate-800 rounded-md transition-colors">Cancel</button>
          <button type="submit" disabled={saving} className="px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-md text-sm font-medium transition-colors disabled:opacity-50">{saving ? 'Saving...' : 'Save Changes'}</button>
        </div>
      </form>
    </div>
  );
}
