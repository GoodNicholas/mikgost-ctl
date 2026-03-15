import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface ConfigState {
  themeMode: 'dark' | 'light';
  language: 'ru' | 'en';
  toggleTheme: () => void;
  setLanguage: (lang: 'ru' | 'en') => void;
}

export const useConfigStore = create<ConfigState>()(
  persist(
    (set) => ({
      themeMode: 'dark',
      language: 'ru',
      toggleTheme: () =>
        set((s) => ({ themeMode: s.themeMode === 'dark' ? 'light' : 'dark' })),
      setLanguage: (language) => set({ language }),
    }),
    { name: 'mikgost-config' }
  )
);
