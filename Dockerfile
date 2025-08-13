FROM centos:7.5

COPY --chown=work output/ /home/work/

RUN echo -e "LISTEN_PORT : 8080" >> /home/work/conf/port.conf

WORKDIR /home/work
USER work

CMD ["sh", "bin/start.sh"]