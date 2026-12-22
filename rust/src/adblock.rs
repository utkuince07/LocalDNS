//! Reklam engelleyici ve zararlı site koruması: listedeki adlar 0.0.0.0 ile cevaplanır.
//! (Listeler bir sonraki adımda taşınacak; şimdilik yalnızca kullanıcının elle engellediği adlar.)
use std::collections::HashSet;
use std::sync::{LazyLock, RwLock};

static LIST: LazyLock<RwLock<HashSet<String>>> = LazyLock::new(|| RwLock::new(HashSet::new()));

/// Ad (ya da üst alanı) listede mi? Listedeyse kaynağın adı
pub fn listed_by(name: &str) -> Option<&'static str> {
    let l = LIST.read().unwrap();
    if l.is_empty() {
        return None;
    }
    let mut n = name;
    loop {
        if l.contains(n) {
            return Some("reklam engeli");
        }
        match n.find('.') {
            Some(i) => n = &n[i + 1..],
            None => return None,
        }
    }
}
