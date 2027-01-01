FROM golang:1.19

# The JTS port is generated from JTS's Java sources, its runtime's test vectors
# and tables are recorded from the JDK, and its oracle tests run JTS itself.
COPY --from=eclipse-temurin:21.0.9_10-jdk /opt/java/openjdk /opt/java/openjdk
ENV JAVA_HOME=/opt/java/openjdk
ENV PATH=$JAVA_HOME/bin:$PATH

# The containers run as the host's user, who doesn't have a home directory in
# the image. Go needs one for its build cache.
ENV HOME=/tmp
