//! resolv.conf okuma (Linux ve macOS)
use std::net::IpAddr;

pub fn parse(p: &str) -> Vec<IpAddr> {
    let Ok(s) = std::fs::read_to_string(p) else {
        return vec![];
    };
    s.lines()
        .filter_map(|l| {
            let f: Vec<&str> = l.split_whitespace().collect();
            if f.len() == 2 && f[0] == "nameserver" {
                f[1].parse::<IpAddr>()
                    .ok()
                    .filter(|ip| ip.is_ipv4() && !ip.is_loopback())
            } else {
                None
            }
        })
        .collect()
}
