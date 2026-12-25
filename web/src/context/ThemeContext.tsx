import React from 'react';
import { ThemeContext } from './theme';

export const ThemeProvider: React.FC<{ isDark: boolean; toggle: () => void; children: React.ReactNode }> = ({
  isDark,
  toggle,
  children,
}) => {
  return <ThemeContext.Provider value={{ isDark, toggle, toggleTheme: toggle }}>{children}</ThemeContext.Provider>;
};
