import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/langcodex.dart' as langcodex;

class NewReleases extends StatefulWidget {
  const NewReleases(String this.mimetype, {super.key});

  final String mimetype;

  @override
  State<NewReleases> createState() => _NewReleasesState();
}

class _NewReleasesState extends State<NewReleases> with ds.Stateful, ds.LoadingState {
  lib.KnownLatestResponse _result = lib.KnownLatestResponse();

  @override
  void initState() {
    super.initState();
    ds.postframe(() => _load());
  }

  @override
  void didUpdateWidget(NewReleases oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.mimetype != widget.mimetype) {
      _load();
    }
  }

  Future<void> _load() async {
    setState(() => loading = true);
    final auth = context.authz.meta.request;

    return httpx
        .withRetry(
          () => context.apilibrary.known.latest(
            lib.known.latestRequest(
              language: langcodex.locale().languageCode,
              adult: false,
              mimetype: widget.mimetype,
            ),
            options: [auth],
          ),
          checks: httpx.RetryChecks.cachewarmer,
        )
        .then(
          (resp) => setState(() {
            _result = resp;
            loading = false;
          }),
        )
        .catchError((cause) {
          setState(() {
            loading = false;
          });
        }, test: httpx.ErrorsTest.notimplemented)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.http.auto(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        }, test: httpx.ErrorsTest.httpauto)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    return ds.Carousel(
      title: const Text('New Releases'),
      constraints: BoxConstraints.tightForFinite(height: 256),
      background: ds.Repeat(() => lib.KnownMediaCard(lib.Known(), icon: ds.Empty)),
      empty: Text(
        'media library is initializing...',
        textAlign: TextAlign.center,
        style: TextStyle(color: Colors.grey),
      ),
      items: _result.items
          .map(
            (k) => lib.KnownMediaLocator(
              k,
              icon: Icons.download,
              help: lib.KnownMediaDisplay.hintReleases,
              onChange: (v) {
                setState(() {
                  _result = lib.KnownLatestResponse(
                    next: _result.next,
                    items: ds.fnOnChange(_result.items, v, (o) => o.id == k.id),
                  );
                });
              },
            ),
          )
          .toList(),
      loading: loading,
      cause: cause,
    );
  }
}
