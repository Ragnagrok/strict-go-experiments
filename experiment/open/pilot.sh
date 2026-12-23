#!/bin/sh
# the three that do not count, one after the other
R=${LLM_DIR:?the directory of the model and its runs}; socat UNIX-LISTEN:$R/run-sock/model.sock,fork,unlink-early TCP:127.0.0.1:8080 & P=$!
sleep 1
for k in a b c; do
  d=$R/runs/pilot/$k
  $R/agent/session.sh $d $R/runs/pilot-out/$k $R/tools $R/run-sock/model.sock "Do the task of TASK.md in the directory $d

Work only inside that directory. Do not start other agents. When it is done, reply in under 60 words with what you did and anything of the spec that you were not sure of."
  echo "$k: $(cat $R/runs/pilot-out/$k/seconds) seconds, exit $(cat $R/runs/pilot-out/$k/exit)"
done
kill $P
