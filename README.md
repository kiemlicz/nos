# NOde Shutdown – NOS 

Shutdown node based on annotation, useful for homelab purposes to save electricity.  
Performs `drain` first

NOde Shutdown – NOS, or "nose" from Polish, whatever suits you

## Requirements

The following command must run non-interactively: `ssh user@node "sudo systemctl poweroff"`

To do this:  
1. Create an SSH keypair and distribute it among Kubernetes nodes.  
2. Create a dedicated user with NOPASSWD sudo for shutdown command and alike

The following script can help:  
```
#!/usr/bin/env bash

set -e

export NOS_KEY="$1"
export NOS_USERNAME="${2-nos}"

if [ -z "$1" ]; then
  echo "Usage : $0 <public_key> [username - otherwise 'nos']"
  exit 11
fi

NODES=("user@host1" "root@host2" "root@host3" "non-root@host4")

for conn in "${NODES[@]}"; do
  echo "Configuring: $conn"
  ssh -t "$conn" "sudo bash -c '
      useradd -m -s /bin/bash $NOS_USERNAME
      mkdir -p /home/$NOS_USERNAME/.ssh
      echo \"$NOS_KEY\" > /home/$NOS_USERNAME/.ssh/authorized_keys
      chmod 700 /home/$NOS_USERNAME/.ssh
      chmod 600 /home/$NOS_USERNAME/.ssh/authorized_keys
      chown -R $NOS_USERNAME:$NOS_USERNAME /home/$NOS_USERNAME/.ssh
      echo \"$NOS_USERNAME ALL=(ALL) NOPASSWD: /usr/bin/systemctl poweroff, /usr/sbin/shutdown, /usr/sbin/reboot\" | tee /etc/sudoers.d/nos-shutdown
      chmod 440 /etc/sudoers.d/nos-shutdown
  '"
done
```
