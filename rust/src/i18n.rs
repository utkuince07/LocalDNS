//! Arayüz dilleri: Türkçe ve İngilizce metinler arayüzde (ui.html); diğer 14 dilin Türkçe metin -> çeviri tabloları
//! (i18n/*.json) /i18n/<kod>.js olarak sunulur.

pub const LANGS: [(&str, &str); 16] = [
    ("tr", "Türkçe"),
    ("en", "English"),
    ("es", "Español"),
    ("de", "Deutsch"),
    ("fr", "Français"),
    ("pt", "Português"),
    ("it", "Italiano"),
    ("ru", "Русский"),
    ("ar", "العربية"),
    ("zh", "中文（简体）"),
    ("ja", "日本語"),
    ("ko", "한국어"),
    ("hi", "हिन्दी"),
    ("bn", "বাংলা"),
    ("id", "Bahasa Indonesia"),
    ("vi", "Tiếng Việt"),
];

pub fn base(code: &str) -> Option<&'static str> {
    Some(match code {
        "es" => include_str!("../../i18n/es.json"),
        "de" => include_str!("../../i18n/de.json"),
        "fr" => include_str!("../../i18n/fr.json"),
        "pt" => include_str!("../../i18n/pt.json"),
        "it" => include_str!("../../i18n/it.json"),
        "ru" => include_str!("../../i18n/ru.json"),
        "ar" => include_str!("../../i18n/ar.json"),
        "zh" => include_str!("../../i18n/zh.json"),
        "ja" => include_str!("../../i18n/ja.json"),
        "ko" => include_str!("../../i18n/ko.json"),
        "hi" => include_str!("../../i18n/hi.json"),
        "bn" => include_str!("../../i18n/bn.json"),
        "id" => include_str!("../../i18n/id.json"),
        "vi" => include_str!("../../i18n/vi.json"),
        _ => return None,
    })
}

pub fn valid(code: &str) -> bool {
    LANGS.iter().any(|l| l.0 == code)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn langs() {
        for (code, _) in &LANGS[2..] {
            let m: serde_json::Map<String, serde_json::Value> =
                serde_json::from_str(base(code).unwrap()).unwrap();
            assert!(m.len() > 300, "{code}");
        }
        assert!(valid("tr") && valid("en") && valid("ar") && !valid("xx") && base("tr").is_none());
    }
}
