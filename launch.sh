#!/bin/bash
# launch.sh

S_SC=1dofukehoxyoreruvagnobunidarlegu
S_UR=https://share.tyss.io
S_ST=/store/Upload/Share/
S_PT=6000
S_MF=100000000   # 100MB
S_MT=10000000000 # 10GB
S_MI=4320        # 3 Days

# /var/www/share/share -port 6000 -public https://share.tyss.io -data /store/Upload/Share/ -max-file 100000000 -max-total 10000000000 -min-per-gig 4320
#/var/www/share/share -port $S_PT -public $S_UR -data $S_ST -max-file $S_MF -max-total $S_MT -min-per-gig $S_MI
/var/www/share/share -debug -port $S_PT -public $S_UR -data $S_ST -max-file $S_MF -max-total $S_MT -min-per-gig $S_MI
