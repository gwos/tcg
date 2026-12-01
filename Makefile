# Top-level Makefile for TCG code.
#
# Builds the libtransit C API library and installs it with its headers under
# install/, where C clients such as DataGeyser expect to find them.

# We need a place to store header files as a final result of our code
# construction, where we can specify some parent directory for header
# files that is not either "build" (which is totally non-descriptive)
# or "include" (which also is not specific to this package).
INSTALL_BASE_DIRECTORY = install

LIBTRANSIT_DIRECTORY = libtransit

.PHONY	: all

all	: ${LIBTRANSIT_DIRECTORY}/libtransit.so

.PHONY	: install

install	: ${INSTALL_BASE_DIRECTORY}/include/tcg/libtransit_compat.h ${INSTALL_BASE_DIRECTORY}/lib/libtransit.so

${INSTALL_BASE_DIRECTORY}/include/tcg/libtransit_compat.h	: ${LIBTRANSIT_DIRECTORY}/libtransit_compat.h | ${INSTALL_BASE_DIRECTORY}/include/tcg
	cp -p $< $@

${INSTALL_BASE_DIRECTORY}/lib/libtransit.so	: ${LIBTRANSIT_DIRECTORY}/libtransit.so | ${INSTALL_BASE_DIRECTORY}/lib
	cp -p $< $@

# For the libtransit targets, there are many more dependencies than we ought to be
# keeping track of here, and they are all tracked instead in the subsidiary Makefile
# where those targets are actually built.  So we simply force an unconditional descent
# into the subdirectory and attempt to make there.  That will handle all the details of
# build dependencies, at the cost of one unconditional recursive make.  The grouped
# target (&:, GNU make 4.3 or later) makes a parallel build run it only once.
.PHONY	: ${LIBTRANSIT_DIRECTORY}

${LIBTRANSIT_DIRECTORY}/libtransit_compat.h ${LIBTRANSIT_DIRECTORY}/libtransit.so	&: ${LIBTRANSIT_DIRECTORY}
	make -C ${LIBTRANSIT_DIRECTORY}

${INSTALL_BASE_DIRECTORY}/include/tcg ${INSTALL_BASE_DIRECTORY}/lib	:
	mkdir -p $@

.PHONY	: clean

clean	:
	rm -rf ${INSTALL_BASE_DIRECTORY}
	make -C libtransit clean

.PHONY	: realclean distclean

realclean distclean	: clean
