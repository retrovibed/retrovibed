import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/google/api.dart' as google;
import 'api.dart' as apid;
import 'api.dev.dart' as apifake;

class APIPublishing {
  final apid.FnPublishingPublish publish;
  final apid.FnPublishingSearch search;
  final apid.FnPublishingTombstone tombstone;

  const APIPublishing({
    this.publish = apid.publishing.publish,
    this.search = apid.publishing.search,
    this.tombstone = apid.publishing.tombstone,
  });

  // every function defaults to its fake, so a test overrides only what it cares about.
  const APIPublishing.fake({
    this.publish = apifake.publishing.publish,
    this.search = apifake.publishing.search,
    this.tombstone = apifake.publishing.tombstone,
  });
}

class APIMetrics {
  final apid.FnMetricsSearch search;
  final apid.FnMetricsSync sync;

  const APIMetrics({
    this.search = apid.metrics.search,
    this.sync = apid.metrics.sync,
  });

  const APIMetrics.fake({
    this.search = apifake.metrics.search,
    this.sync = apifake.metrics.sync,
  });
}

class APISocials {
  final apid.FnSocialsSearch search;
  final apid.FnSocialsUpdate update;
  final apid.FnSocialsEnable enable;
  final apid.FnSocialsDisable disable;

  const APISocials({
    this.search = apid.socials.search,
    this.update = apid.socials.update,
    this.enable = apid.socials.enable,
    this.disable = apid.socials.disable,
  });

  const APISocials.fake({
    this.search = apifake.socials.search,
    this.update = apifake.socials.update,
    this.enable = apifake.socials.enable,
    this.disable = apifake.socials.disable,
  });
}

class APICommunities {
  final apid.FnCommunitySearch search;
  final apid.FnCommunitySearch hosted;
  final apid.FnCommunitiesDiscover discover;
  final apid.FnCommunitiesCreate create;
  final apid.FnCommunitiesDelete delete;
  final apid.FnCommunitiesUpdate update;
  final apid.FnCommunitiesPublished published;
  final apid.FnCommunitiesSubscribe subscribe;
  final apid.FnCommunitiesResync resync;

  const APICommunities({
    this.search = apid.communities.search,
    this.hosted = apid.communities.hosted,
    this.discover = apid.communities.discover,
    this.create = apid.communities.create,
    this.delete = apid.communities.delete,
    this.update = apid.communities.update,
    this.published = apid.communities.published,
    this.subscribe = apid.communities.subscribe,
    this.resync = apid.communities.resync,
  });

  const APICommunities.fake({
    this.search = apifake.communities.search,
    this.hosted = apifake.communities.empty,
    this.discover = apifake.communities.discover,
    this.create = apifake.communities.create,
    this.delete = apifake.communities.delete,
    this.update = apifake.communities.update,
    this.published = apifake.communities.published,
    this.subscribe = apifake.communities.subscribe,
    this.resync = apifake.communities.resync,
  });
}

class APIPublishers {
  final apid.FnPublishersSearch search;
  final apid.FnPublishersFind find;
  final apid.FnPublishersUpload upload;
  final apid.FnPublishersUpdate update;
  final apid.FnPublishersClone clone;
  final apid.FnPublishersDelete delete;

  const APIPublishers({
    this.search = apid.publishers.search,
    this.find = apid.publishers.find,
    this.upload = apid.publishers.upload,
    this.update = apid.publishers.update,
    this.clone = apid.publishers.clone,
    this.delete = apid.publishers.delete,
  });

  const APIPublishers.fake({
    this.search = apifake.publishers.search,
    this.find = apifake.publishers.find,
    this.upload = apifake.publishers.upload,
    this.update = apifake.publishers.update,
    this.clone = apifake.publishers.clone,
    this.delete = apifake.publishers.delete,
  });
}

class APIPublisherEnvironment {
  final apid.FnEnvironmentGet get;
  final apid.FnEnvironmentUpdate update;
  final apid.FnEnvironmentDelete delete;

  const APIPublisherEnvironment({
    this.get = apid.publisherenvironment.get,
    this.update = apid.publisherenvironment.update,
    this.delete = apid.publisherenvironment.delete,
  });

  const APIPublisherEnvironment.fake({
    this.get = apifake.publisherenvironment.get,
    this.update = apifake.publisherenvironment.update,
    this.delete = apifake.publisherenvironment.delete,
  });
}

class APIYouTube {
  final google.FnYouTubeStatus status;
  final google.FnYouTubeUnlink unlink;

  const APIYouTube({
    this.status = google.YouTube.status,
    this.unlink = google.YouTube.unlink,
  });

  const APIYouTube.fake({
    this.status = apifake.youtube.status,
    this.unlink = apifake.youtube.unlink,
  });
}

class EndpointsCommunity {
  final APIPublishing publishing;
  final APIMetrics metrics;
  final APISocials socials;
  final APICommunities communities;
  final APIPublishers publishers;
  final APIPublisherEnvironment environment;
  final APIYouTube youtube;

  const EndpointsCommunity({
    this.publishing = const APIPublishing(),
    this.metrics = const APIMetrics(),
    this.socials = const APISocials(),
    this.communities = const APICommunities(),
    this.publishers = const APIPublishers(),
    this.environment = const APIPublisherEnvironment(),
    this.youtube = const APIYouTube(),
  });
}

class ScopeCommunity extends InheritedWidget {
  static const ScopeCommunity real = ScopeCommunity(api: EndpointsCommunity(), child: SizedBox());
  final EndpointsCommunity api;

  const ScopeCommunity({required this.api, required super.child, super.key});

  // every group is faked unless overridden:
  //   ScopeCommunity.fake(CommunityList(), communities: APICommunities.fake(search: _mock))
  factory ScopeCommunity.fake(
    Widget child, {
    Key? key,
    APIPublishing publishing = const APIPublishing.fake(),
    APIMetrics metrics = const APIMetrics.fake(),
    APISocials socials = const APISocials.fake(),
    APICommunities communities = const APICommunities.fake(),
    APIPublishers publishers = const APIPublishers.fake(),
    APIPublisherEnvironment environment = const APIPublisherEnvironment.fake(),
    APIYouTube youtube = const APIYouTube.fake(),
  }) {
    return ScopeCommunity(
      key: key,
      child: child,
      api: EndpointsCommunity(
        publishing: publishing,
        metrics: metrics,
        socials: socials,
        communities: communities,
        publishers: publishers,
        environment: environment,
        youtube: youtube,
      ),
    );
  }

  @override
  bool updateShouldNotify(ScopeCommunity old) => false;
}

extension APICommunityContext on BuildContext {
  // the nearest ScopeCommunity, or the real calls. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  EndpointsCommunity get apicommunity =>
      getInheritedWidgetOfExactType<ScopeCommunity>()?.api ?? ScopeCommunity.real.api;
}
