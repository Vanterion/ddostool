#!/usr/bin/env bash
# Cr. Vanterion
# ddostool — kernel tuning for super/ultra (root)

sysctl -w net.core.wmem_max=536870912
sysctl -w net.core.wmem_default=268435456
sysctl -w net.core.rmem_max=536870912
sysctl -w net.core.rmem_default=268435456
sysctl -w net.core.netdev_max_backlog=1048576
sysctl -w net.netfilter.nf_conntrack_max=4194304 2>/dev/null || true
sysctl -w net.ipv4.tcp_rmem="4096 262144 536870912"
sysctl -w net.ipv4.tcp_wmem="4096 262144 536870912"
sysctl -w net.ipv4.tcp_max_syn_backlog=262144
sysctl -w net.ipv4.tcp_tw_reuse=1
sysctl -w net.ipv4.tcp_fin_timeout=15
sysctl -w fs.file-max=4194304
sysctl -w fs.epoll.max_user_watches=4194304
sysctl -w fs.nr_open=4194304
sysctl -w vm.max_map_count=262144
sysctl -w vm.swappiness=0

cat >> /etc/security/limits.conf <<EOF
*  soft  nofile  4194304
*  hard  nofile  4194304
*  soft  memlock unlimited
*  hard  memlock unlimited
EOF

ulimit -n 4194304
echo "[+] kernel tuned. verify:"
sysctl net.core.wmem_max fs.file-max vm.max_map_count
ulimit -n
