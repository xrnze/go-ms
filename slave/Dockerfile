FROM postgres:16

COPY setup-slave.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/setup-slave.sh

ENTRYPOINT ["setup-slave.sh"]
