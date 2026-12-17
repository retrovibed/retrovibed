import 'package:material_ui/material_ui.dart';
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIMedia {
  final apid.FnMediaSearch search;
  final apid.FnMediaFind random;
  final apid.FnMediaUpdate update;
  final apid.FnMediaUpdate metadatasync;
  final apid.FnMediaDelete delete;
  final apid.FnMediaDownload download;
  final apid.FnUploadRequest upload;

  const APIMedia({
    this.search = apid.media.search,
    this.random = apid.media.random,
    this.update = apid.media.update,
    this.metadatasync = apid.media.metadatasync,
    this.delete = apid.media.delete,
    this.download = apid.media.download,
    this.upload = apid.media.upload,
  });

  // a scope below another one replaces only what it must, e.g. a search bound to a remote host.
  APIMedia copyWith({
    apid.FnMediaSearch? search,
    apid.FnMediaFind? random,
    apid.FnMediaUpdate? update,
    apid.FnMediaUpdate? metadatasync,
    apid.FnMediaDelete? delete,
    apid.FnMediaDownload? download,
    apid.FnUploadRequest? upload,
  }) {
    return APIMedia(
      search: search ?? this.search,
      random: random ?? this.random,
      update: update ?? this.update,
      metadatasync: metadatasync ?? this.metadatasync,
      delete: delete ?? this.delete,
      download: download ?? this.download,
      upload: upload ?? this.upload,
    );
  }

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIMedia.fake({
    this.search = apifake.media.search,
    this.random = apifake.media.random,
    this.update = apifake.media.update,
    this.metadatasync = apifake.media.metadatasync,
    this.delete = apifake.media.delete,
    this.download = apifake.media.download,
    this.upload = apifake.media.upload,
  });
}

class APIDiscovered {
  final apid.FnDownloadSearch available;
  final apid.FnDownloadSearch downloading;
  final apid.FnDownloadWatch watch;
  final apid.FnDownloadGet get;
  final apid.FnDownloadUpdate update;
  final apid.FnDownloadDelete reset;
  final apid.FnDownloadDelete delete;
  final apid.FnDownloadBegin download;
  final apid.FnMagnetCreate magnet;
  final apid.FnDownloadMetadataSync metadatasync;
  final apid.FnUploadRequest upload;

  const APIDiscovered({
    this.available = apid.discovered.available,
    this.downloading = apid.discovered.downloading,
    this.watch = apid.discovered.watch,
    this.get = apid.discovered.get,
    this.update = apid.discovered.update,
    this.reset = apid.discovered.reset,
    this.delete = apid.discovered.delete,
    this.download = apid.discovered.download,
    this.magnet = apid.discovered.magnet,
    this.metadatasync = apid.discovered.metadatasync,
    this.upload = apid.discovered.upload,
  });

  const APIDiscovered.fake({
    this.available = apifake.discovered.available,
    this.downloading = apifake.discovered.downloading,
    this.watch = apifake.discovered.watch,
    this.get = apifake.discovered.get,
    this.update = apifake.discovered.update,
    this.reset = apifake.discovered.reset,
    this.delete = apifake.discovered.delete,
    this.download = apifake.discovered.download,
    this.magnet = apifake.discovered.magnet,
    this.metadatasync = apifake.discovered.metadatasync,
    this.upload = apifake.discovered.upload,
  });
}

class EndpointsMedia {
  final APIMedia media;
  final APIDiscovered discovered;

  const EndpointsMedia({
    this.media = const APIMedia(),
    this.discovered = const APIDiscovered(),
  });
}

class ScopeMedia extends InheritedWidget {
  static final ScopeMedia real = ScopeMedia(api: EndpointsMedia(), child: const SizedBox());
  final EndpointsMedia api;

  const ScopeMedia({required this.api, required super.child, super.key});

  // every group is faked unless overridden:
  //   ScopeMedia.fake(Child(), media: APIMedia.fake(search: apifake.media.empty))
  factory ScopeMedia.fake(
    Widget child, {
    Key? key,
    APIMedia media = const APIMedia.fake(),
    APIDiscovered discovered = const APIDiscovered.fake(),
  }) {
    return ScopeMedia(
      key: key,
      child: child,
      api: EndpointsMedia(media: media, discovered: discovered),
    );
  }

  @override
  bool updateShouldNotify(ScopeMedia old) => false;
}

extension APIMediaContext on BuildContext {
  // the nearest ScopeMedia, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  EndpointsMedia get apimedia => getInheritedWidgetOfExactType<ScopeMedia>()?.api ?? ScopeMedia.real.api;
}
