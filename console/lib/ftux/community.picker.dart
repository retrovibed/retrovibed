import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/community/community.pb.dart';
import 'api.dart';

/// Fetches the curated default community suggestions and lets the user pick
/// which ones to subscribe to. Calls [onDone] once the user has either
/// subscribed or skipped — the caller owns dismissing itself in response.
class CommunityPicker extends StatefulWidget {
  final VoidCallback onDone;
  const CommunityPicker({super.key, required this.onDone});

  @override
  State<CommunityPicker> createState() => _CommunityPickerState();
}

class _CommunityPickerState extends State<CommunityPicker> with ds.Stateful, ds.LoadingState {
  bool _fetched = false;
  List<Community> _suggestions = [];
  final Set<String> _selected = {};

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_fetched) return;
    _fetched = true;

    final auth = [context.authz.meta.request];
    ftux
        .defaults(options: auth)
        .then((resp) {
          setState(() {
            _suggestions = resp.community;
            loading = false;
          });
        })
        .catchError((cause) {
          // nothing to do when offline
          _subscribe();
        }, test: ds.errors.network.offline)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  void _subscribe() {
    final c = _selected.toList();
    if (c.length == 0) return widget.onDone();
    final auth = [context.authz.meta.request];
    ftux.subscribe(c, options: auth).then((_) => widget.onDone());
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return ds.Container(
      padding: defaults.padding,
      margin: defaults.margin,
      constraints: const BoxConstraints(maxWidth: 512),
      ds.loading.Guard(
        cause: cause,
        loading: loading,
        Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: defaults.spacing,
          children: [
            Text("Get Started", style: theme.textTheme.titleMedium),
            const Text(
              "Retrovibed can subscribe you to a few curated communities to get "
              "you started. Pick the ones you're interested in.",
            ),
            const Divider(),
            for (final suggestion in _suggestions)
              forms.Checkbox(
                Text(suggestion.description),
                description: Text(suggestion.url),
                value: _selected.contains(suggestion.id),
                onChanged: (v) => setState(() {
                  if (v ?? false) {
                    _selected.add(suggestion.id);
                  } else {
                    _selected.remove(suggestion.id);
                  }
                }),
              ),
            Row(
              mainAxisAlignment: MainAxisAlignment.end,
              spacing: defaults.spacing,
              children: [
                ds.LoadingButton(const Text('Continue'), onPressed: () async => _subscribe()),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
