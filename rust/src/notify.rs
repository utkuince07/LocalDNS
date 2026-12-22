//! Bağlantı uyarıları (kopma, geri gelme): kayda yazılır, arayüz son uyarıyı gösterir; Windows'ta tepsi balonu.
use std::sync::Mutex;

#[derive(Clone, Default)]
pub struct Alert {
    pub title: String,
    pub text: String,
    pub bad: bool,
    pub t: i64,
}

pub static LAST: Mutex<Option<Alert>> = Mutex::new(None);

pub fn alert(title: &str, text: &str, bad: bool) {
    crate::applog!("{} {title} {text}", if bad { "[!]" } else { "[OK]" });
    *LAST.lock().unwrap() = Some(Alert {
        title: title.into(),
        text: text.into(),
        bad,
        t: crate::util::unix(),
    });
    if !crate::config::get().no_notify {
        crate::ui::show_balloon(title, text);
    }
}
