// Demo/mock data was removed during the Delala completion work (2026-12-14).
// The frontend now talks to the real Go backend for every critical flow and
// surfaces real errors instead of fake data. These empty exports remain only
// so any stale import fails visibly as empty rather than serving mock content.
import type { Inquiry, LeaderboardEntry, MarketObservation, Property } from '@/types';

export const DEMO_PROPERTIES: Property[] = [];
export const DEMO_INQUIRIES: Inquiry[] = [];
export const DEMO_MARKET_OBSERVATIONS: MarketObservation[] = [];
export const DEMO_LEADERBOARD: LeaderboardEntry[] = [];
