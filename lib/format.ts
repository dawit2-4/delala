export function formatEtb(amount: number): string {
  return `ETB ${new Intl.NumberFormat('en-US').format(Math.round(amount))}`;
}

export function formatEtbCompact(amount: number): string {
  if (amount >= 1_000_000) {
    const m = amount / 1_000_000;
    return `ETB ${m % 1 === 0 ? m : m.toFixed(1)}M`;
  }
  if (amount >= 1_000) {
    return `ETB ${Math.round(amount / 1_000)}K`;
  }
  return formatEtb(amount);
}

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('en-GB', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  });
}

export function timeAgo(iso: string): string {
  const seconds = Math.floor((Date.now() - new Date(iso).getTime()) / 1000);
  if (seconds < 60) return 'just now';
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  if (days < 30) return `${days}d ago`;
  return formatDate(iso);
}

export function propertyTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    HOUSE: 'House',
    APARTMENT: 'Apartment',
    VILLA: 'Villa',
    CONDOMINIUM: 'Condominium',
    LAND: 'Land',
    COMMERCIAL: 'Commercial',
  };
  return labels[type] ?? type;
}

export function statusLabel(status: string): string {
  if (status === 'INACTIVE') return 'Draft';
  return status.charAt(0) + status.slice(1).toLowerCase().replace(/_/g, ' ');
}

export function inquiryStatusLabel(status: string): string {
  return status.charAt(0) + status.slice(1).toLowerCase().replace(/_/g, ' ');
}

export function maskPhone(phone: string): string {
  return phone.slice(0, 6) + ' XXX XXX';
}
