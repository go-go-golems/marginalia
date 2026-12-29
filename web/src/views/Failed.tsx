import { why } from '../api/client.ts';

export const Failed = ({ error }: { error: unknown }) => (
  <p className="page dim">{why(error)}</p>
);
