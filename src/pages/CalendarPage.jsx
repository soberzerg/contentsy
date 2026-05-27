import { useState, useEffect } from 'react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { getWeekDays, getMonthDays, formatDate } from '../lib/utils';
import { getScheduledPosts } from '../lib/api';

export default function CalendarPage() {
  const [view, setView] = useState('month');
  const [currentDate, setCurrentDate] = useState(new Date());
  const [posts, setPosts] = useState([]);

  useEffect(() => {
    loadPosts();
  }, [currentDate, view]);

  const loadPosts = async () => {
    try {
      const start = view === 'week' ? getWeekDays(currentDate)[0] : new Date(currentDate.getFullYear(), currentDate.getMonth(), 1);
      const end = view === 'week' ? getWeekDays(currentDate)[6] : new Date(currentDate.getFullYear(), currentDate.getMonth() + 1, 0);
      const data = await getScheduledPosts({
        start: start.toISOString().split('T')[0],
        end: end.toISOString().split('T')[0],
      });
      setPosts(data.items || data || []);
    } catch (err) {
      console.error(err);
    }
  };

  const prev = () => {
    const d = new Date(currentDate);
    if (view === 'week') d.setDate(d.getDate() - 7);
    else d.setMonth(d.getMonth() - 1);
    setCurrentDate(d);
  };

  const next = () => {
    const d = new Date(currentDate);
    if (view === 'week') d.setDate(d.getDate() + 7);
    else d.setMonth(d.getMonth() + 1);
    setCurrentDate(d);
  };

  const today = () => setCurrentDate(new Date());

  const days = view === 'week' ? getWeekDays(currentDate) : getMonthDays(currentDate);
  const dayNames = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

  const getPostsForDay = (day) => {
    const dateStr = day.toISOString().split('T')[0];
    return posts.filter((p) => p.scheduled_at?.split('T')[0] === dateStr);
  };

  const isToday = (day) => {
    const t = new Date();
    return day.toDateString() === t.toDateString();
  };

  const isCurrentMonth = (day) => {
    return day.getMonth() === currentDate.getMonth();
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-4">
        <h1 className="text-2xl font-semibold text-gray-900 dark:text-white">Calendar</h1>
        <div className="flex items-center gap-3">
          <div className="flex bg-gray-100 dark:bg-slate-800 rounded-md p-1">
            <button onClick={() => setView('week')} className={`px-3 py-1 text-sm rounded transition-colors ${view === 'week' ? 'bg-white dark:bg-slate-700 shadow text-gray-900 dark:text-white' : 'text-gray-600 dark:text-slate-400'}`}>Week</button>
            <button onClick={() => setView('month')} className={`px-3 py-1 text-sm rounded transition-colors ${view === 'month' ? 'bg-white dark:bg-slate-700 shadow text-gray-900 dark:text-white' : 'text-gray-600 dark:text-slate-400'}`}>Month</button>
          </div>
          <button onClick={today} className="px-3 py-1 text-sm text-primary-600 dark:text-primary-400 hover:underline">Today</button>
          <div className="flex items-center gap-1">
            <button onClick={prev} className="p-2 hover:bg-gray-100 dark:hover:bg-slate-800 rounded-md transition-colors"><ChevronLeft size={16} /></button>
            <span className="text-sm font-medium text-gray-900 dark:text-white w-32 text-center">{view === 'month' ? currentDate.toLocaleDateString('en-US', { month: 'long', year: 'numeric' }) : `Week of ${getWeekDays(currentDate)[0].toLocaleDateString('en-US', { month: 'short', day: 'numeric' })}`}</span>
            <button onClick={next} className="p-2 hover:bg-gray-100 dark:hover:bg-slate-800 rounded-md transition-colors"><ChevronRight size={16} /></button>
          </div>
        </div>
      </div>

      {view === 'month' && (
        <div className="grid grid-cols-7 gap-px bg-gray-200 dark:bg-slate-700 rounded-lg overflow-hidden">
          {dayNames.map((name) => (
            <div key={name} className="bg-gray-50 dark:bg-slate-800 p-2 text-center text-xs font-medium text-gray-500 dark:text-slate-400">{name}</div>
          ))}
          {days.map((day, i) => {
            const dayPosts = getPostsForDay(day);
            return (
              <div key={i} className={`bg-white dark:bg-slate-900 min-h-24 p-1 ${!isCurrentMonth(day) ? 'opacity-50' : ''}`}>
                <div className={`text-xs p-1 mb-1 w-6 h-6 flex items-center justify-center rounded-full ${isToday(day) ? 'bg-primary-600 text-white' : 'text-gray-600 dark:text-slate-400'}`}>{day.getDate()}</div>
                <div className="space-y-1">
                  {dayPosts.slice(0, 3).map((p) => (
                    <div key={p.id} className="text-xs p-1 bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-400 rounded truncate">{p.title || 'Post'}</div>
                  ))}
                  {dayPosts.length > 3 && <div className="text-xs text-gray-500 dark:text-slate-400">+{dayPosts.length - 3} more</div>}
                </div>
              </div>
            );
          })}
        </div>
      )}

      {view === 'week' && (
        <div className="grid grid-cols-7 gap-px bg-gray-200 dark:bg-slate-700 rounded-lg overflow-hidden">
          {days.map((day, i) => (
            <div key={i} className="bg-white dark:bg-slate-900 p-4 min-h-48">
              <div className={`text-sm font-medium mb-2 ${isToday(day) ? 'text-primary-600 dark:text-primary-400' : 'text-gray-700 dark:text-slate-300'}`}>{dayNames[i]} {day.getDate()}</div>
              <div className="space-y-1">
                {getPostsForDay(day).map((p) => (
                  <div key={p.id} className="text-xs p-2 bg-blue-100 dark:bg-blue-900/30 text-blue-700 dark:text-blue-400 rounded">{p.title || 'Post'}</div>
                ))}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
