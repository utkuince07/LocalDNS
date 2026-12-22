//! Arayüz dilleri: Türkçe ve İngilizce metinler kodda; diğer 14 dil Türkçe metin -> çeviri tabloları (eski sürümün
//! i18n/*.json dosyaları ve yeni pencereye özgü metinler için i18n/extra.json). Yalnızca seçili dilin tablosu
//! bellekte tutulur.
use std::collections::HashMap;
use std::sync::RwLock;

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

const EXTRA: &str = include_str!("../i18n/extra.json");

fn base(code: &str) -> Option<&'static str> {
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

static CUR: RwLock<(String, Option<HashMap<String, String>>)> = RwLock::new((String::new(), None));

fn table(code: &str) -> Option<HashMap<String, String>> {
    let mut m: HashMap<String, String> = serde_json::from_str(base(code)?).unwrap_or_default();
    let extra: HashMap<String, HashMap<String, String>> =
        serde_json::from_str(EXTRA).unwrap_or_default();
    for (tr, langs) in extra {
        if let Some(v) = langs.get(code) {
            m.insert(tr, v.clone());
        }
    }
    m.shrink_to_fit();
    Some(m)
}

/// bilinmeyen dil Türkçe sayılır
pub fn set_lang(code: &str) {
    let code = if LANGS.iter().any(|l| l.0 == code) {
        code
    } else {
        "tr"
    };
    *CUR.write().unwrap() = (code.to_string(), table(code));
}

pub fn current() -> String {
    let c = CUR.read().unwrap().0.clone();
    if c.is_empty() {
        "tr".into()
    } else {
        c
    }
}

/// Türkçe metnin seçili dildeki karşılığı; çevirisi yoksa İngilizcesi
pub fn t(tr: &str, en: &str) -> String {
    let g = CUR.read().unwrap();
    match g.0.as_str() {
        "" | "tr" => tr.into(),
        "en" => en.into(),
        _ => {
            g.1.as_ref()
                .and_then(|m| m.get(tr))
                .cloned()
                .unwrap_or_else(|| en.into())
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    /// pencerede kullanılan her metnin 14 dilde çevirisi var
    #[test]
    fn all_translated() {
        let src = [include_str!("../ui/app.slint"), include_str!("ui.rs")].concat();
        let mut keys = Vec::new();
        for part in src.split("t(\"").skip(1) {
            if let Some(end) = part.find("\",") {
                let k = &part[..end];
                if !k.contains('"') && !k.is_empty() {
                    keys.push(k.replace("\\\"", "\""));
                }
            }
        }
        assert!(keys.len() > 60, "{}", keys.len());
        let mut missing = Vec::new();
        for (code, _) in &LANGS[2..] {
            let m = table(code).unwrap();
            for k in &keys {
                if !m.contains_key(k) {
                    missing.push(format!("{code}: {k}"));
                }
            }
        }
        assert!(
            missing.is_empty(),
            "çevirisi olmayanlar:\n{}",
            missing.join("\n")
        );
    }

    #[test]
    fn lookup() {
        set_lang("de");
        assert_eq!(t("Ayarlar", "Settings"), "Einstellungen");
        assert_eq!(t("yok-boyle-bir-metin", "fallback"), "fallback");
        set_lang("xx");
        assert_eq!(current(), "tr");
        assert_eq!(t("Ayarlar", "Settings"), "Ayarlar");
    }
}
