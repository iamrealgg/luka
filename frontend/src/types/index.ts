export interface SearchResult {
  id: string;
  title: string;
  description: string;
  url: string;
  score: number;
  highlights?: Record<string, any>;
}

export interface SearchResponse {
  results: SearchResult[];
  total: number;
  time_taken: string;
  suggestions?: string[];
}

export interface AutoCompleteResponse {
  suggestions: string[];
}