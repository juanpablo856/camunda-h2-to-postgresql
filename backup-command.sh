#!/bin/sh
set -eu

# Example: dump a Camunda H2 database to backup.sql. Adjust the -url path to your install.
JAR=h2-2.1.210.jar
[ -f "$JAR" ] || curl -fsSLO "https://repo1.maven.org/maven2/com/h2database/h2/2.1.210/$JAR"
echo "a7395ae43062f9237eb441137b789c518c7d4c2f  $JAR" | shasum -c -

java -cp "$JAR" org.h2.tools.Script -url jdbc:h2:/opt/camunda/camunda-h2-default/process-engine -user sa -password sa -options columns
