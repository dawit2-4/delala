/**
 * Ethiopian location catalogue for easy location selection.
 *
 * Cities and Addis Ababa sefers (neighborhoods) brokers and buyers can
 * pick from a searchable list instead of typing. Coverage aims at every
 * well-known sefer across all 11 Addis Ababa sub-cities; anyone whose
 * sefer is still missing can type their own place name — free-text
 * custom locations stay allowed everywhere this catalogue is used, and
 * existing listings with values outside the catalogue keep working.
 *
 * Each entry carries its Amharic name so search works in both scripts
 * (typing ቦሌ finds Bole). English stays the stored/displayed name until
 * the Amharic UI is approved. Coordinates are APPROXIMATE area centres
 * (good enough to prefill a map pin the broker then drags/clicks to the
 * exact spot) — they are not surveyed points.
 */

export interface LocationOption {
  /** Display + stored name, e.g. "Bole" or "Hawassa". */
  name: string;
  /** Amharic name, e.g. "ቦሌ". Searchable; shown as a dropdown hint. */
  amharic: string;
  /** City the place belongs to (the place itself for cities). */
  city: string;
  kind: 'city' | 'neighborhood';
  /** Addis Ababa sub-city for neighborhoods, e.g. "Bole". */
  subCity?: string;
  /** Approximate centre, for map-pin prefill only. */
  latitude: number;
  longitude: number;
}

function city(name: string, amharic: string, latitude: number, longitude: number): LocationOption {
  return { name, amharic, city: name, kind: 'city', latitude, longitude };
}

function area(
  name: string,
  amharic: string,
  subCity: string,
  latitude: number,
  longitude: number,
): LocationOption {
  return { name, amharic, city: 'Addis Ababa', kind: 'neighborhood', subCity, latitude, longitude };
}

export const ETHIOPIAN_CITIES: LocationOption[] = [
  city('Addis Ababa', 'አዲስ አበባ', 9.03, 38.74),
  city('Dire Dawa', 'ድሬዳዋ', 9.593, 41.866),
  city('Mekelle', 'መቀሌ', 13.497, 39.469),
  city('Gondar', 'ጎንደር', 12.603, 37.452),
  city('Hawassa', 'ሐዋሳ', 7.062, 38.476),
  city('Bahir Dar', 'ባሕር ዳር', 11.574, 37.361),
  city('Adama', 'አዳማ', 8.54, 39.27),
  city('Jimma', 'ጅማ', 7.673, 36.835),
  city('Dessie', 'ደሴ', 11.133, 39.633),
  city('Jigjiga', 'ጅግጅጋ', 9.35, 42.8),
  city('Shashamane', 'ሻሸመኔ', 7.2, 38.6),
  city('Bishoftu', 'ቢሾፍቱ', 8.752, 38.978),
  city('Arba Minch', 'አርባ ምንጭ', 6.033, 37.55),
  city('Hosaena', 'ሆሳዕና', 7.55, 37.85),
  city('Harar', 'ሐረር', 9.31, 42.118),
  city('Dilla', 'ዲላ', 6.417, 38.317),
  city('Nekemte', 'ነቀምቴ', 9.083, 36.55),
  city('Debre Birhan', 'ደብረ ብርሃን', 9.683, 39.533),
  city('Asella', 'አሰላ', 7.95, 39.133),
  city('Kombolcha', 'ኮምቦልቻ', 11.083, 39.733),
  city('Debre Markos', 'ደብረ ማርቆስ', 10.333, 37.733),
  city('Wolaita Sodo', 'ወላይታ ሶዶ', 6.85, 37.75),
  city('Assosa', 'አሶሳ', 10.067, 34.533),
  city('Gambella', 'ጋምቤላ', 8.25, 34.583),
  city('Semera', 'ሰመራ', 11.792, 41.008),
  city('Burayu', 'ቡራዩ', 9.047, 38.654),
  city('Sebeta', 'ሰበታ', 8.912, 38.626),
  city('Sululta', 'ሱሉልታ', 9.183, 38.75),
  city('Alemgena', 'አለም ገና', 8.94, 38.59),
  city('Dukem', 'ዱከም', 8.8, 38.9),
  city('Mojo', 'ሞጆ', 8.59, 39.12),
  city('Holeta', 'ሆለታ', 9.06, 38.5),
  city('Ambo', 'አምቦ', 8.98, 37.85),
  city('Woliso', 'ወሊሶ', 8.54, 37.97),
  city('Sendafa', 'ሰንዳፋ', 9.15, 39.03),
  city('Fiche', 'ፊጬ', 9.79, 38.73),
  city('Wolkite', 'ወልቂጤ', 8.28, 37.78),
  city('Butajira', 'ቡታጅራ', 8.12, 38.37),
  city('Worabe', 'ወራቤ', 8.08, 38.19),
  city('Durame', 'ዱራሜ', 7.24, 37.89),
  city('Bule Hora', 'ቡሌ ሆራ', 5.58, 38.42),
  city('Yirgacheffe', 'ይርጋጨፌ', 6.16, 38.2),
  city('Yabelo', 'ያቤሎ', 4.88, 38.08),
  city('Moyale', 'ሞያሌ', 3.52, 39.05),
  city('Negele Borana', 'ነገሌ ቦረና', 5.33, 39.58),
  city('Shakiso', 'ሻኪሶ', 5.78, 38.9),
  city('Bonga', 'ቦንጋ', 7.27, 36.25),
  city('Mizan Teferi', 'ሚዛን ተፈሪ', 6.99, 35.58),
  city('Tepi', 'ቴፒ', 7.2, 35.43),
  city('Mettu', 'መቱ', 8.3, 35.57),
  city('Gimbi', 'ጊምቢ', 9.17, 35.83),
  city('Dembi Dolo', 'ደምቢ ዶሎ', 8.53, 34.8),
  city('Bedelle', 'በደሌ', 8.45, 36.35),
  city('Agaro', 'አጋሮ', 7.85, 36.65),
  city('Woldia', 'ወልድያ', 11.83, 39.6),
  city('Lalibela', 'ላሊበላ', 12.03, 39.04),
  city('Debre Tabor', 'ደብረ ታቦር', 11.85, 38.02),
  city('Debark', 'ደባርቅ', 13.15, 37.9),
  city('Axum', 'አክሱም', 14.13, 38.72),
  city('Adwa', 'ዓድዋ', 14.17, 38.9),
  city('Shire', 'ሽሬ', 14.1, 38.28),
  city('Adigrat', 'ዓዲግራት', 14.27, 39.46),
  city('Alamata', 'አላማጣ', 12.42, 39.55),
  city('Kemise', 'ከሚሴ', 10.72, 39.87),
  city('Injibara', 'እንጅባራ', 10.95, 36.93),
  city('Finote Selam', 'ፍኖተ ሰላም', 10.7, 37.27),
  city('Metema', 'መተማ', 12.97, 36.15),
  city('Humera', 'ሁመራ', 14.28, 36.62),
  city('Gode', 'ጎዴ', 5.95, 43.55),
  city('Kebri Dehar', 'ቀብሪ ደሐር', 6.73, 44.27),
];

/** Addis Ababa sefers across all 11 sub-cities (subCity on each entry). */
export const ADDIS_NEIGHBORHOODS: LocationOption[] = [
  area('Bole', 'ቦሌ', 'Bole', 8.99, 38.79),
  area('Yeka', 'የካ', 'Yeka', 9.03, 38.82),
  area('Kirkos', 'ቂርቆስ', 'Kirkos', 9.01, 38.76),
  area('Lideta', 'ልደታ', 'Lideta', 9.01, 38.74),
  area('Arada', 'አራዳ', 'Arada', 9.035, 38.757),
  area('Addis Ketema', 'አዲስ ከተማ', 'Addis Ketema', 9.035, 38.735),
  area('Kolfe Keranio', 'ኮልፌ ቀራኒዮ', 'Kolfe Keranio', 9.02, 38.69),
  area('Nifas Silk-Lafto', 'ንፋስ ስልክ ላፍቶ', 'Nifas Silk-Lafto', 8.96, 38.72),
  area('Akaki Kality', 'አቃቂ ቃሊቲ', 'Akaki Kality', 8.89, 38.79),
  area('Gulele', 'ጉለሌ', 'Gulele', 9.07, 38.75),
  area('Lemi Kura', 'ለሚ ኩራ', 'Lemi Kura', 9.02, 38.87),
  area('CMC', 'ሲኤምሲ', 'Lemi Kura', 9.02, 38.85),
  area('Summit', 'ሰሚት', 'Lemi Kura', 9.01, 38.86),
  area('Ayat', 'አያት', 'Lemi Kura', 9.02, 38.89),
  area('Lebu', 'ለቡ', 'Nifas Silk-Lafto', 8.94, 38.71),
  area('Jemo', 'ጀሞ', 'Kolfe Keranio', 8.94, 38.69),
  area('Gerji', 'ገርጂ', 'Bole', 9.0, 38.81),
  area('Megenagna', 'መገናኛ', 'Yeka', 9.02, 38.8),
  area('Piassa', 'ፒያሳ', 'Arada', 9.035, 38.75),
  area('Kazanchis', 'ካዛንቺስ', 'Kirkos', 9.018, 38.765),
  area('Saris', 'ሳሪስ', 'Nifas Silk-Lafto', 8.93, 38.76),
  area('Kaliti', 'ቃሊቲ', 'Akaki Kality', 8.91, 38.79),
  area('Tafo', 'ታፎ', 'Lemi Kura', 9.06, 38.86),
  area('Kara', 'ካራ', 'Lemi Kura', 9.04, 38.87),
  area('Goro', 'ጎሮ', 'Lemi Kura', 8.99, 38.84),
  area('Hayat', 'ሀያት', 'Lemi Kura', 9.0, 38.87),
  area('Alem Bank', 'አለም ባንክ', 'Kolfe Keranio', 8.93, 38.7),
  area('Bethel', 'ቤተል', 'Kolfe Keranio', 8.92, 38.68),
  area('Koye Feche', 'ኮዬ ፈጬ', 'Akaki Kality', 8.89, 38.72),
  area('Bole Michael', 'ቦሌ ሚካኤል', 'Bole', 8.98, 38.81),
  area('Old Airport', 'ድሮ አየር ማረፊያ', 'Nifas Silk-Lafto', 8.99, 38.72),
  area('Bisrate Gabriel', 'ብሥራተ ገብርኤል', 'Nifas Silk-Lafto', 8.995, 38.735),
  area('Wollo Sefer', 'ወሎ ሰፈር', 'Kirkos', 9.0, 38.77),
  area('Gotera', 'ጎተራ', 'Kirkos', 8.98, 38.75),
  area('Kera', 'ቀራ', 'Kirkos', 8.97, 38.74),
  area('Mexico', 'ሜክሲኮ', 'Lideta', 9.01, 38.745),
  area('Legehar', 'ለገሐር', 'Kirkos', 9.015, 38.755),
  area('Urael', 'ኡራኤል', 'Kirkos', 9.005, 38.775),
  area('22 Mazoria', '22 ማዞሪያ', 'Bole', 9.02, 38.785),
  area('Kotebe', 'ኮተቤ', 'Yeka', 9.05, 38.83),
  area('Shiro Meda', 'ሽሮ ሜዳ', 'Gulele', 9.06, 38.76),
  area('Entoto', 'እንጦጦ', 'Gulele', 9.08, 38.76),
  area('Ferensay', 'ፈረንሳይ', 'Yeka', 9.045, 38.795),
  area('Meri', 'ሜሪ', 'Lemi Kura', 9.03, 38.86),
  area('Haile Garment', 'ኃይሌ ጋርመንት', 'Nifas Silk-Lafto', 8.92, 38.74),
  area('Lafto', 'ላፍቶ', 'Nifas Silk-Lafto', 8.95, 38.71),
  area('Zenebework', 'ዘነበወርቅ', 'Kolfe Keranio', 8.97, 38.7),
  area('Asko', 'አስኮ', 'Kolfe Keranio', 9.03, 38.68),
  area('Winget', 'ዊንጌት', 'Addis Ketema', 9.04, 38.7),
  area('Kolfe', 'ኮልፌ', 'Kolfe Keranio', 9.02, 38.71),
  area('Bole Arabsa', 'ቦሌ አረብሳ', 'Bole', 8.955, 38.865),
  area('Bole Bulbula', 'ቦሌ ቡልቡላ', 'Bole', 8.95, 38.835),
  area('Bole Medhanialem', 'ቦሌ መድኃኔዓለም', 'Bole', 8.995, 38.785),
  area('Bole Atlas', 'ቦሌ አትላስ', 'Bole', 8.992, 38.8),
  area('Bole Brass', 'ቦሌ ብራስ', 'Bole', 8.988, 38.793),
  area('Jacros', 'ጃክሮስ', 'Bole', 9.005, 38.83),
  area('Wosen', 'ወሰን', 'Bole', 9.01, 38.84),
  area('Fiyel Bet', 'ፍየል ቤት', 'Bole', 8.982, 38.83),
  area('Gurd Shola', 'ጉርድ ሾላ', 'Bole', 9.015, 38.815),
  area('Hayahulet', 'ሀያ ሁለት', 'Bole', 9.015, 38.785),
  area('Imperial', 'ኢምፔሪያል', 'Bole', 9.005, 38.79),
  area('Bole Dembel', 'ቦሌ ደምበል', 'Bole', 8.985, 38.78),
  area('Rwanda', 'ሩዋንዳ', 'Bole', 8.97, 38.82),
  area('Bole Airport', 'ቦሌ አየር ማረፊያ', 'Bole', 8.975, 38.8),
  area('Shola', 'ሾላ', 'Yeka', 9.025, 38.815),
  area('Lem Hotel', 'ለም ሆቴል', 'Yeka', 9.03, 38.8),
  area('Yeka Abado', 'የካ አባዶ', 'Yeka', 9.04, 38.84),
  area('Kebena', 'ከበና', 'Yeka', 9.045, 38.775),
  area('Jan Meda', 'ጃን ሜዳ', 'Yeka', 9.04, 38.765),
  area('Lam Beret', 'ላም በረት', 'Yeka', 9.04, 38.8),
  area('British Embassy', 'ብሪቲሽ ኤምባሲ', 'Yeka', 9.035, 38.79),
  area('Yeka Michael', 'የካ ሚካኤል', 'Yeka', 9.045, 38.81),
  area('Kotebe Kara', 'ኮተቤ ካራ', 'Yeka', 9.055, 38.845),
  area('Anbessa Garage', 'አንበሳ ጋራዥ', 'Yeka', 9.028, 38.805),
  area('Sar Bet', 'ሳር ቤት', 'Kirkos', 9.0, 38.745),
  area('Lancha', 'ላንቻ', 'Kirkos', 9.005, 38.755),
  area('Stadium', 'ስታዲየም', 'Kirkos', 9.015, 38.76),
  area('Bambis', 'ባምቢስ', 'Kirkos', 9.01, 38.765),
  area('Estifanos', 'እስጢፋኖስ', 'Kirkos', 9.015, 38.77),
  area('Cherkos', 'ቸርቆስ', 'Kirkos', 9.005, 38.765),
  area('Ras Desta', 'ራስ ደስታ', 'Kirkos', 9.012, 38.75),
  area('National Theatre', 'ብሔራዊ ቲያትር', 'Kirkos', 9.02, 38.75),
  area('Balcha', 'ባልቻ', 'Lideta', 9.005, 38.74),
  area('Geja Sefer', 'ጌጃ ሰፈር', 'Lideta', 9.015, 38.735),
  area('Tor Hailoch', 'ጦር ኃይሎች', 'Lideta', 9.02, 38.72),
  area('Abnet', 'አብነት', 'Lideta', 9.01, 38.73),
  area('Sengatera', 'ሰንገተራ', 'Lideta', 9.02, 38.74),
  area('Tikur Anbessa', 'ጥቁር አንበሳ', 'Lideta', 9.02, 38.745),
  area('Lideta Michael', 'ልደታ ሚካኤል', 'Lideta', 9.008, 38.738),
  area('Arat Kilo', 'አራት ኪሎ', 'Arada', 9.03, 38.765),
  area('Sidist Kilo', 'ስድስት ኪሎ', 'Arada', 9.045, 38.76),
  area('Amist Kilo', 'አምስት ኪሎ', 'Arada', 9.04, 38.76),
  area('Dejach Wube', 'ደጃች ውቤ', 'Arada', 9.04, 38.75),
  area('Tewodros Square', 'ቴዎድሮስ አደባባይ', 'Arada', 9.03, 38.75),
  area('Doro Manekia', 'ዶሮ ማነቂያ', 'Arada', 9.04, 38.745),
  area('Gojam Berenda', 'ጎጃም በረንዳ', 'Arada', 9.045, 38.74),
  area('Afincho Ber', 'አፍንጮ በር', 'Arada', 9.05, 38.755),
  area('Ambassador', 'አምባሳደር', 'Arada', 9.025, 38.755),
  area('Churchill', 'ቸርችል', 'Arada', 9.028, 38.752),
  area('Merkato', 'መርካቶ', 'Addis Ketema', 9.03, 38.735),
  area('Autobus Tera', 'አውቶቡስ ተራ', 'Addis Ketema', 9.025, 38.72),
  area('Amanuel', 'አማኑኤል', 'Addis Ketema', 9.035, 38.715),
  area('Sebategna', 'ሰባተኛ', 'Addis Ketema', 9.03, 38.725),
  area('Teklehaimanot', 'ተክለ ሃይማኖት', 'Addis Ketema', 9.025, 38.74),
  area('Shewa Dabo', 'ሸዋ ዳቦ', 'Addis Ketema', 9.032, 38.73),
  area('Addis Ketema Michael', 'አዲስ ከተማ ሚካኤል', 'Addis Ketema', 9.04, 38.728),
  area('Keranio', 'ቀራኒዮ', 'Kolfe Keranio', 9.01, 38.67),
  area('Ayertena', 'አየር ጤና', 'Kolfe Keranio', 8.99, 38.68),
  area('Jemo 1', 'ጀሞ 1', 'Kolfe Keranio', 8.945, 38.685),
  area('Jemo 2', 'ጀሞ 2', 'Kolfe Keranio', 8.935, 38.68),
  area('Jemo 3', 'ጀሞ 3', 'Kolfe Keranio', 8.925, 38.675),
  area('Lebu Mebrat Hail', 'ለቡ መብራት ኃይል', 'Kolfe Keranio', 8.935, 38.715),
  area('Kara Kore', 'ካራ ቆሬ', 'Kolfe Keranio', 9.0, 38.66),
  area('Kolfe Michael', 'ኮልፌ ሚካኤል', 'Kolfe Keranio', 9.015, 38.7),
  area('Asko Addis Sefer', 'አስኮ አዲስ ሰፈር', 'Kolfe Keranio', 9.035, 38.675),
  area('Nifas Silk', 'ንፋስ ስልክ', 'Nifas Silk-Lafto', 8.97, 38.75),
  area('Gofa', 'ጎፋ', 'Nifas Silk-Lafto', 8.955, 38.745),
  area('Gofa Mebrat Hail', 'ጎፋ መብራት ኃይል', 'Nifas Silk-Lafto', 8.95, 38.735),
  area('German Adebabay', 'ጀርመን አደባባይ', 'Nifas Silk-Lafto', 8.965, 38.735),
  area('Meshualekia', 'መሷለኪያ', 'Nifas Silk-Lafto', 8.98, 38.73),
  area('Saris Abo', 'ሳሪስ አቦ', 'Nifas Silk-Lafto', 8.925, 38.755),
  area('Lebu Total', 'ለቡ ቶታል', 'Nifas Silk-Lafto', 8.938, 38.705),
  area('Mekanisa', 'መካኒሳ', 'Nifas Silk-Lafto', 8.975, 38.715),
  area('Kera Abo', 'ቀራ አቦ', 'Nifas Silk-Lafto', 8.962, 38.745),
  area('Akaki', 'አቃቂ', 'Akaki Kality', 8.885, 38.785),
  area('Tulu Dimtu', 'ቱሉ ዲምቱ', 'Akaki Kality', 8.87, 38.75),
  area('Kilinto', 'ቂሊንጦ', 'Akaki Kality', 8.885, 38.83),
  area('Gelan', 'ገላን', 'Akaki Kality', 8.83, 38.83),
  area('Kality Gebriel', 'ቃሊቲ ገብርኤል', 'Akaki Kality', 8.905, 38.775),
  area('Akaki Michael', 'አቃቂ ሚካኤል', 'Akaki Kality', 8.88, 38.79),
  area('Addisu Gebeya', 'አዲሱ ገበያ', 'Gulele', 9.055, 38.735),
  area('Kechene', 'ቀጨኔ', 'Gulele', 9.06, 38.745),
  area('Shegole', 'ሸጎሌ', 'Gulele', 9.075, 38.72),
  area('Kusquam', 'ቁስቋም', 'Gulele', 9.065, 38.76),
  area('Semen Mazegaja', 'ሰሜን ማዘጋጃ', 'Gulele', 9.05, 38.755),
  area('Entoto Mariam', 'እንጦጦ ማርያም', 'Gulele', 9.085, 38.765),
  area('CMC Michael', 'ሲኤምሲ ሚካኤል', 'Lemi Kura', 9.025, 38.855),
  area('Lemi', 'ለሚ', 'Lemi Kura', 9.03, 38.88),
  area('Ayat Sefere Selam', 'አያት ሰፈረ ሰላም', 'Lemi Kura', 9.025, 38.9),
  area('Summit Michael', 'ሰሚት ሚካኤል', 'Lemi Kura', 9.015, 38.865),
  area('Goro Michael', 'ጎሮ ሚካኤል', 'Lemi Kura', 8.995, 38.845),
  area('Tafo Michael', 'ታፎ ሚካኤል', 'Lemi Kura', 9.065, 38.865),
];

/** Every selectable place: Addis neighborhoods first, then cities. */
export const ALL_LOCATIONS: LocationOption[] = [...ADDIS_NEIGHBORHOODS, ...ETHIOPIAN_CITIES];

function normalize(text: string): string {
  return text.trim().toLowerCase().replace(/[-_]+/g, ' ').replace(/\s+/g, ' ');
}

/**
 * Search the catalogue in English or Amharic. Prefix matches (either
 * script) rank first, then substring matches. An empty query returns
 * the full list (grouped by the caller).
 */
export function searchLocations(
  query: string,
  options: LocationOption[] = ALL_LOCATIONS,
): LocationOption[] {
  const q = normalize(query);
  if (!q) return options;
  const prefix: LocationOption[] = [];
  const substring: LocationOption[] = [];
  for (const option of options) {
    const name = normalize(option.name);
    const amharic = normalize(option.amharic);
    if (name.startsWith(q) || amharic.startsWith(q)) prefix.push(option);
    else if (name.includes(q) || amharic.includes(q)) substring.push(option);
  }
  return [...prefix, ...substring];
}

/** Exact (case-insensitive, either script) catalogue match, or null for custom text. */
export function findLocation(
  name: string,
  options: LocationOption[] = ALL_LOCATIONS,
): LocationOption | null {
  const target = normalize(name);
  if (!target) return null;
  return (
    options.find((o) => normalize(o.name) === target || normalize(o.amharic) === target) ?? null
  );
}
