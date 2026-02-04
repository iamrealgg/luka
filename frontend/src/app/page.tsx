'use client';

import { useState, useEffect, useCallback } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import SearchBar from '@/components/SearchBar';
import SearchResults from '@/components/SearchResults';
import { searchAPI } from '@/lib/api';
import type { SearchResponse } from '@/types';

export default function Home() {
  const [query, setQuery] = useState('');
  const [results, setResults] = useState<SearchResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [suggestions, setSuggestions] = useState<string[]>([]);

  const handleSearch = useCallback(async (searchQuery: string) => {
    if (!searchQuery.trim()) return;

    setLoading(true);
    try {
      const data = await searchAPI.search(searchQuery);
      setResults(data);
    } catch (error) {
      console.error('Erreur de recherche:', error);
    } finally {
      setLoading(false);
    }
  }, []);

  const handleAutoComplete = useCallback(async (input: string) => {
    if (input.length < 2) {
      setSuggestions([]);
      return;
    }

    try {
      const data = await searchAPI.autoComplete(input);
      setSuggestions(data.suggestions);
    } catch (error) {
      console.error('Erreur autocomplétion:', error);
    }
  }, []);

  useEffect(() => {
    const debounce = setTimeout(() => {
      if (query) {
        handleAutoComplete(query);
      }
    }, 300);

    return () => clearTimeout(debounce);
  }, [query, handleAutoComplete]);

  return (
    <main className="min-h-screen bg-gradient-to-br from-blue-50 via-white to-purple-50">
      <div className="container mx-auto px-4 py-8">
        {/* Header */}
        <motion.header
          initial={{ opacity: 0, y: -20 }}
          animate={{ opacity: 1, y: 0 }}
          className="text-center mb-12"
        >
          <h1 className="text-6xl font-bold bg-gradient-to-r from-blue-600 to-purple-600 bg-clip-text text-transparent mb-4">
            LUKA
          </h1>
          <p className="text-gray-600 text-lg">
            Le moteur de recherche intelligent et ultra-rapide
          </p>
        </motion.header>

        {/* Search Bar */}
        <SearchBar
          query={query}
          setQuery={setQuery}
          onSearch={handleSearch}
          suggestions={suggestions}
          loading={loading}
        />

        {/* Results */}
        <AnimatePresence mode="wait">
          {results && (
            <SearchResults results={results} loading={loading} />
          )}
        </AnimatePresence>

        {/* Trending */}
        {!results && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="mt-16 text-center"
          >
            <h2 className="text-2xl font-semibold mb-6 text-gray-800">
              Tendances du moment
            </h2>
            <div className="flex flex-wrap justify-center gap-3">
              {['Intelligence Artificielle', 'Blockchain', 'Web3', 'ChatGPT', 'React'].map((trend) => (
                <button
                  key={trend}
                  onClick={() => {
                    setQuery(trend);
                    handleSearch(trend);
                  }}
                  className="px-6 py-3 bg-white rounded-full shadow-md hover:shadow-lg transition-shadow duration-200 text-gray-700 hover:text-blue-600"
                >
                  {trend}
                </button>
              ))}
            </div>
          </motion.div>
        )}
      </div>
    </main>
  );
}