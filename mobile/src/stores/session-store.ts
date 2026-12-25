import { create } from 'zustand';

export type SessionStatus = 'unknown' | 'signedOut' | 'signedIn';

type SessionState = {
  status: SessionStatus;
  setStatus: (status: SessionStatus) => void;
};

// Tokens stay in SecureStore. This store only tracks whether a session exists.
export const useSessionStore = create<SessionState>((set) => ({
  status: 'unknown',
  setStatus: (status) => set({ status }),
}));
