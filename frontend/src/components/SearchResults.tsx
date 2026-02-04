'use client';

import { motion } from 'framer-motion';
import { FiExternalLink, FiClock } from 'react-icons/fi';
import type { SearchResponse } from '@/types';

interface SearchResultsProps {
  results: SearchResponse;
  loading: boolean;
}

export default function SearchResults({ results, loading }: SearchResultsProps) {
  if (loading) {
    return (
      <div className="flex justify-center items-center py-20">
        <div className="w-12 h-12 border-4 border-blue-600 border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      className="max-w-4xl mx-auto mt-8"
    >
      {/* Stats */}
      <div className="flex items-center justify-between mb-6 text-sm text-gray-600">
        <p>
          Environ <strong>{results.total.toLocaleString()}</strong> résultats
        </p>
        <p className="flex items-center gap-2">
          <FiClock />
          {results.time_taken}
        </p>
      </div>

      {/* Results */}
      <div className="space-y-6">
        {results.results.map((result, index) => (
          <motion.article
            key={result.id}
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: index * 0.05 }}
            className="bg-white rounded-xl p-6 shadow-md hover:shadow-xl transition-shadow duration-200"
          >
            <a
              href={result.url}
              target="_blank"
              rel="noopener noreferrer"
              className="group"
            >
              <div className="flex items-start justify-between mb-2">
                <h2 className="text-xl font-semibold text-blue-600 group-hover:text-blue-700 transition-colors">
                  {result.title}
                </h2>
                <FiExternalLink className="text-gray-400 group-hover:text-blue-600 transition-colors flex-shrink-0 ml-2" />
              </div>
              
              <p className="text-sm text-green-700 mb-2">{result.url}</p>
              
              <p className="text-gray-700 leading-relaxed">
                {result.description}
              </p>

              {result.highlights && (
                <div className="mt-3 text-sm text-gray-600">
                  <span className="font-semibold">Extraits: </span>
                  <span dangerouslySetInnerHTML={{ __html: Object.values(result.highlights)[0] as string }} />
                </div>
              )}
            </a>
          </motion.article>
        ))}
      </div>
    </motion.div>
  );
}