import 'dart:async';
import 'package:app_links/app_links.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/billing/api.scope.dart';
import 'package:retrovibed/community/api.dart' as community;
import 'package:retrovibed/community/api.scope.dart';
import 'package:retrovibed/community/community.detail.dart';
import 'package:retrovibed/community/link.content.dart';

typedef SubscribeAction =
    Future<void> Function(BuildContext context, community.Community community, String attribution);

Stream<Uri> _defaultUriStream() => AppLinks().uriLinkStream;
Future<Uri?> _defaultInitialUri() => AppLinks().getInitialLink();

class DeepLink extends StatefulWidget {
  final Widget child;
  final SubscribeAction subscribe;
  final Stream<Uri> Function() uriStream;
  final Future<Uri?> Function() initialUri;

  const DeepLink(
    this.child, {
    super.key,
    this.subscribe = handleSubscribeAction,
    this.uriStream = _defaultUriStream,
    this.initialUri = _defaultInitialUri,
  });

  @override
  State<DeepLink> createState() => _DeepLinkState();
}

class _DeepLinkState extends State<DeepLink> with ds.Stateful, ds.LoadingState {
  StreamSubscription<Uri>? _sub;
  Widget _overlay = ds.Empty;

  @override
  void initState() {
    super.initState();

    _sub = widget.uriStream().listen(_handleUri);
    widget
        .initialUri()
        .then((uri) {
          if (uri != null) _handleUri(uri);
        })
        .whenComplete(
          () => setState(() {
            loading = false;
          }),
        )
        .ignore();
  }

  @override
  void dispose() {
    _sub?.cancel();
    super.dispose();
  }

  void _dismiss() {
    setState(() => _overlay = ds.Empty);
  }

  Future<void> _handleUri(Uri uri) {
    final host = uri.host;
    if (host == 'invite.retrovibe.space') {
      return _handleInvite(uri);
    }

    if (host.endsWith('.community.retrovibe.space')) {
      return _handleCommunity(uri);
    }

    return Future.sync(() {});
  }

  Future<void> _handleInvite(Uri uri) {
    final attribution = uri.queryParameters['a'] ?? '';
    if (attribution.isEmpty) return Future.sync(() {});

    return context.apibilling.consumeAttribution(
      attribution,
      options: [context.session.request],
    );
  }

  Future<void> _handleCommunity(Uri uri) {
    final domain = uri.host.split('.').first;
    if (domain.isEmpty) return Future.sync(() {});
    final communities = context.apicommunity.communities;
    final options = [context.authz.cloud.request];

    return context.authz.meta.auto
        .then((v) {
          // a guest has no cloud session.
          if (v.token.localOnly) return Future<community.CommunitySearchResponse>.error(http.Response('', 405));
          return httpx.withRetry(
            () => communities.hosted(community.CommunitySearchRequest(query: domain), options: options),
          );
        })
        .then((response) {
          // similar communities are found as well.
          final found = response.items.where((i) => Uri.tryParse(i.url)?.host == uri.host);
          if (found.isEmpty) {
            setState(
              () => cause = ds.errors.cause.text('community not found', onTap: () => this.cause = ds.Cause.zero),
            );
            return Future.sync(() {});
          }

          final c = found.first;
          setState(
            () => _overlay = ds.Masked(
              alignment: Alignment.center,
              ds.Confirmation.yesNo(
                content: Column(
                  children: [CommunityDetail(community: c)],
                ),
                onConfirm: (context) {
                  widget
                      .subscribe(context, c, '')
                      .catchError((e, s) {
                        setState(() => cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero));
                        return Future.error(e);
                      })
                      .whenComplete(_dismiss)
                      .ignore();
                },
                onCancel: (_) => _dismiss(),
              ),
            ),
          );

          return Future.sync(() {});
        })
        .catchError((e) {
          setState(() => cause = ds.errors.http.auto(e, onTap: () => this.cause = ds.Cause.zero));
        })
        .whenComplete(() => setState(() => loading = false));
  }

  @override
  Widget build(BuildContext context) {
    return Stack(
      children: [
        ds.loading.Boundary(
          widget.child,
          loading: loading,
          cause: cause,
          origin: '_DeepLinkState',
        ),
        _overlay,
      ],
    );
  }
}
