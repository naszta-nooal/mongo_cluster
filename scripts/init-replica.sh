#!/bin/bash

echo "Starting replica set initialization"
sleep 10

mongosh --host mongo1:27017 <<EOF
var cfg = {
    "_id": "rs0",
    "members": [
        {
            "_id": 0,
            "host": "mongo1:27017"
        },
        {
            "_id": 1,
            "host": "mongo2:27017"
        },
        {
            "_id": 2,
            "host": "mongo3:27017"
        }
    ]
};
rs.initiate(cfg);
EOF

echo "Replica set initialized"