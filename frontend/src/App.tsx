import React, { useState, useEffect, useRef } from 'react';
import axios from 'axios';
import { motion, AnimatePresence } from 'framer-motion';
import { Search, Zap, Activity, Database, BarChart3, Clock } from 'lucide-react';
import { BarChart, Bar, Tooltip, ResponsiveContainer, Cell } from 'recharts';

interface Document {
  id: string;
  title: string;
  content: string;
  metadata?: Record<string, string>;
}

export default function App() {
  const [query, setQuery] = useState('');
  const [results, setResults] = useState<Document[]>([]);
  const [suggestions, setSuggestions] = useState<string[]>([]);
  const [isSearching, setIsSearching] = useState(false);
  const [connected, setConnected] = useState(false);
  const [searchTime, setSearchTime] = useState(0);
  const [performanceData, setPerformanceData] = useState<{name: string, value: number}[]>([]);
  const ws = useRef<WebSocket | null>(null);

  useEffect(() => {
    // Connect to WebSocket for real-time capabilities
    ws.current = new WebSocket('ws://localhost:8080/ws');
    ws.current.onopen = () => setConnected(true);
    ws.current.onclose = () => setConnected(false);
    ws.current.onmessage = (event: MessageEvent) => {
      const data = JSON.parse(event.data);
      if (data.query === query) {
        setResults(data.results || []);
        setSuggestions(data.suggestions || []);
        setIsSearching(false);
      }
    };

    return () => ws.current?.close();
  }, [query]);

  const handleSearch = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const q = e.target.value;
    setQuery(q);
    if (!q) {
      setResults([]);
      return;
    }
    
    const start = performance.now();
    setIsSearching(true);
    if (ws.current && ws.current.readyState === WebSocket.OPEN) {
      ws.current.send(q);
      const end = performance.now();
      setSearchTime(end - start);
    } else {
      // Fallback to REST
      try {
        const res = await axios.get(`http://localhost:8080/search?q=${q}`);
        setResults(res.data.results || []);
        setSuggestions(res.data.suggestions || []);
        const end = performance.now();
        setSearchTime(end - start);
        
        // Update charts
        setPerformanceData((prev: {name: string, value: number}[]) => [
          ...prev.slice(-9),
          { name: q, value: Number((end - start).toFixed(2)) }
        ]);
      } catch (err) {
        console.error(err);
      }
      setIsSearching(false);
    }
  };

  const indexSample = async () => {
    const samples = [
      { id: '1', title: 'Go Concurrency', content: 'Goroutines and channels make concurrent programming easy.' },
      { id: '2', title: 'Rust Memory Safety', content: 'Ownership and borrowing ensure memory safety without garbage collection.' },
      { id: '3', title: 'Velocity Architecture', content: 'Velocity uses BadgerDB and ONNX for full-text and vector search.' }
    ];
    for (const s of samples) {
      await axios.post('http://localhost:8080/index', s);
    }
    alert('Samples indexed!');
  };

  return (
    <div className="min-h-screen bg-trueblack text-textmain font-sans selection:bg-primary selection:text-trueblack p-8">
      <div className="max-w-4xl mx-auto space-y-12">
        {/* Header */}
        <header className="flex items-center justify-between border-b border-borderline pb-6">
          <div className="flex items-center space-x-3">
            <Zap className="text-primary w-8 h-8" />
            <h1 className="text-3xl font-bold tracking-tight">Velocity</h1>
          </div>
          <div className="flex items-center space-x-6 text-sm">
            <div className="flex items-center space-x-2">
              <div className={`w-2 h-2 rounded-full ${connected ? 'bg-success' : 'bg-warning'}`} />
              <span className="text-textsecondary">ws://localhost:8080</span>
            </div>
            <button 
              onClick={indexSample}
              className="px-4 py-2 rounded-md bg-surface border border-borderline hover:border-primary transition-colors hover:text-primary flex items-center space-x-2"
            >
              <Database className="w-4 h-4" />
              <span>Index Data</span>
            </button>
          </div>
        </header>

        {/* Search Input */}
        <div className="relative group">
          <div className="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
            <Search className={`w-6 h-6 transition-colors ${query ? 'text-primary' : 'text-textsecondary'}`} />
          </div>
          <input
            type="text"
            className="w-full bg-surface border-2 border-borderline rounded-xl py-4 pl-12 pr-4 text-lg focus:outline-none focus:border-primary transition-all text-textmain placeholder-borderline"
            placeholder="Search millions of documents in milliseconds..."
            value={query}
            onChange={handleSearch}
          />
          <div className="absolute inset-y-0 right-0 pr-4 flex items-center space-x-3">
            {searchTime > 0 && (
              <span className="text-xs font-mono text-primary bg-primary/10 px-2 py-1 rounded-md border border-primary/20">
                {searchTime.toFixed(2)}ms
              </span>
            )}
            {isSearching && (
              <Activity className="w-5 h-5 text-primary animate-pulse" />
            )}
          </div>
        </div>

        {/* Suggestions */}
        <AnimatePresence>
          {suggestions.length > 0 && query && (
            <motion.div 
              initial={{ opacity: 0, y: -10 }}
              animate={{ opacity: 1, y: 0 }}
              className="flex items-center space-x-2 overflow-x-auto pb-2 scrollbar-hide"
            >
              <span className="text-xs text-textsecondary whitespace-nowrap uppercase tracking-widest font-bold">Relacionado:</span>
              {suggestions.map(cat => (
                <button
                  key={cat}
                  onClick={() => {
                    setQuery(cat);
                    handleSearch({ target: { value: cat } } as any);
                  }}
                  className="px-3 py-1 rounded-full bg-primary/10 border border-primary/20 text-primary text-xs hover:bg-primary hover:text-trueblack transition-all whitespace-nowrap"
                >
                  {cat}
                </button>
              ))}
            </motion.div>
          )}
        </AnimatePresence>

        {/* Dashboard / Metrics */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <div className="col-span-1 p-4 rounded-xl bg-surface border border-borderline">
            <div className="flex items-center space-x-2 text-textsecondary mb-4 text-xs font-semibold uppercase tracking-wider">
              <Clock className="w-4 h-4 text-primary" />
              <span>Avg Latency</span>
            </div>
            <div className="text-3xl font-bold flex items-baseline space-x-2">
              <span>{searchTime > 0 ? searchTime.toFixed(2) : "0.0"}</span>
              <span className="text-sm font-medium text-textsecondary">ms</span>
            </div>
          </div>
          
          <div className="col-span-1 md:col-span-2 p-4 rounded-xl bg-surface border border-borderline h-[120px]">
            <div className="flex items-center justify-between mb-2">
              <div className="flex items-center space-x-2 text-textsecondary text-xs font-semibold uppercase tracking-wider">
                <BarChart3 className="w-4 h-4 text-primary" />
                <span>Engine Performance (ms)</span>
              </div>
            </div>
            <div className="h-16 w-full">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={performanceData}>
                  <Bar dataKey="value" radius={[2, 2, 0, 0]}>
                    {performanceData.map((_entry, index) => (
                      <Cell key={`cell-${index}`} fill={index === performanceData.length - 1 ? '#00ADD8' : '#262626'} />
                    ))}
                  </Bar>
                  <Tooltip 
                    contentStyle={{ backgroundColor: '#171717', borderColor: '#262626', fontSize: '12px' }}
                    itemStyle={{ color: '#00ADD8' }}
                  />
                </BarChart>
              </ResponsiveContainer>
            </div>
          </div>
        </div>

        {/* Results */}
        <div className="space-y-4">
          <AnimatePresence>
            {results.map((doc, idx) => (
              <motion.div
                key={doc.id}
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -20 }}
                transition={{ delay: idx * 0.05 }}
                className="p-6 rounded-xl bg-surface border border-borderline hover:border-primary/50 transition-colors group cursor-pointer"
              >
                <div className="flex justify-between items-start mb-2">
                  <h3 className="text-xl font-semibold text-textmain group-hover:text-primary transition-colors">
                    {doc.title}
                  </h3>
                  <span className="text-xs bg-borderline text-textsecondary px-2 py-1 rounded">
                    ID: {doc.id}
                  </span>
                </div>
                <p className="text-textsecondary">
                  {doc.content}
                </p>
              </motion.div>
            ))}
          </AnimatePresence>

          {query && results.length === 0 && !isSearching && (
            <div className="text-center py-12 text-textsecondary border border-dashed border-borderline rounded-xl">
              No results found for "{query}"
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
