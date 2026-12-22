//! Bağlıyken denetim: DNS yönlendirmesi bozulduysa (VPN, Windows güncellemesi, ağ değişimi) yeniden kurulur;
//! ağ değiştiyse sağlayıcının yeni DNS sunucuları alınır.
use std::time::Duration;

pub async fn health_loop() {
    let mut broken = 0;
    let mut tick = tokio::time::interval(Duration::from_secs(15));
    tick.tick().await;
    loop {
        tick.tick().await;
        let isp = crate::sys::system_dns_servers();
        if !isp.is_empty() && isp != crate::block::isp_dns() {
            crate::applog!(
                "[i] Ağ değişti; sağlayıcı DNS'i: {}",
                isp.iter()
                    .map(|i| i.to_string())
                    .collect::<Vec<_>>()
                    .join(", ")
            );
            crate::block::set_isp_dns(isp);
            crate::block::reset();
        }
        if crate::sys::route_check().await {
            broken = 0;
            continue;
        }
        broken += 1;
        if broken == 2 {
            crate::notify::alert(
                crate::config::tr("DNS yönlendirmesi bozuldu, yeniden kuruluyor.", "The DNS redirect broke; setting it up again."),
                crate::config::tr("Başka bir program (VPN, güvenlik yazılımı) Windows DNS ayarlarını değiştirmiş olabilir.", "Another program (VPN, security software) may have changed the DNS settings."),
                true,
            );
            if crate::sys::route_on().await {
                broken = 0;
            }
        }
    }
}
