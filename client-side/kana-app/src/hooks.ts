import { useCallback, useState } from 'react';
import { useFocusEffect } from '@react-navigation/native';

export function useLoad<T>(fn: () => Promise<T>, deps: any[] = [], refocus = true) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const run = useCallback(async () => {
    setLoading(true); setError(null);
    try { setData(await fn()); }
    catch (e: any) { setError(e.message ?? 'Bir hata oluştu'); }
    finally { setLoading(false); }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);
  const [first, setFirst] = useState(true);
  useFocusEffect(useCallback(() => {
    if (refocus || first) { setFirst(false); run(); }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [run]));
  return { data, loading, error, reload: run };
}
