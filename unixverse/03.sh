awk 'BEGIN{FS = ","} {print $5}' movies.csv | tail -n1
