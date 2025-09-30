#!/bin/bash
# share.sh
# Launch wrapper for shollz/share Go file share site.
###############################################################################
S_SC=pass                  # Auth bearer token required to interact with site
S_UR=https://share.tyss.io # Site base URL
S_ST=/store/Upload/Share/  # Uploads save location
S_PT=6000                  # Port #
S_MF=100000000             # Max file size in bytes | 100000000 = 100MB
S_MT=10000000000           # Max total size in bytes | 10000000000 = 10GB
S_MI=60                    # Decay rate in minutes/Gigabyte | 60 = 1GB/Hr
###############################################################################

# /var/www/share/share -port 6000 -public https://share.tyss.io -data /store/Upload/Share/ -max-file 100000000 -max-total 10000000000 -min-per-gig 4320
#/var/www/share/share -port $S_PT -public $S_UR -data $S_ST -max-file $S_MF -max-total $S_MT -min-per-gig $S_MI

# Run
/var/www/share/share -port $S_PT -public $S_UR -data $S_ST -max-file $S_MF -max-total $S_MT -min-per-gig $S_MI
