import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'api.dart' as api;
import 'api.scope.dart';
import 'publisher.dropdown.dart';
import 'socials.publisher.row.dart';

// Manage the set of publishers attached to a community.
//
// The table is what this community publishes through - the selections
// themselves, each row resolving its own plugin - and the dropdown is the
// catalog minus those, so a plugin never appears in both at once.
class SocialsPublishers extends StatefulWidget {
  final api.Community community;

  const SocialsPublishers(this.community, {super.key});

  @override
  State<StatefulWidget> createState() => _ListDisplay();
}

class _ListDisplay extends State<SocialsPublishers> with ds.Stateful, ds.LoadingState {
  final ValueNotifier<api.PluginPublisher> _dropdown = ValueNotifier<api.PluginPublisher>(api.PluginPublisher());
  List<api.CommunityPublisher> _attached = [];
  Widget _overlay = ds.Empty;

  @override
  void dispose() {
    _dropdown.dispose();
    super.dispose();
  }

  Future<void> _refresh() {
    setState(() => loading = true);
    return context.apicommunity.socials
        .search(
          api.SocialsSearchRequest()..communities.add(widget.community.id),
          options: [context.authz.meta.request],
        )
        .then((v) {
          setState(() {
            // one community was asked for, so at most one social comes back;
            // none at all means it has attached nothing.
            _attached = v.items.isEmpty ? [] : v.items.first.publishers;
            cause = ds.Cause.zero;
          });
        })
        .catchError((cause) {}, test: httpx.ErrorsTest.err404)
        .catchError((cause) {
          setState(() => this.cause = ds.errors.cause.unauthorized(cause, onTap: () => this.cause = ds.Cause.zero));
        }, test: httpx.ErrorsTest.unauthorized)
        .catchError((cause) {
          setState(() => this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero));
        })
        .whenComplete(() => setState(() => loading = false));
  }

  // enabling is what makes the plugin disappear from the dropdown's results, so
  // the row is only added once the server has recorded the selection.
  void _attach(api.PluginPublisher selected) {
    setState(() => loading = true);
    context.apicommunity.socials
        .enable(
          widget.community.id,
          selected.id,
          options: [context.authz.meta.request],
        )
        .then((v) {
          setState(() {
            _overlay = ds.Empty;
            _attached.add(v.compub);
            cause = ds.Cause.zero;
          });
        })
        .catchError((cause) {
          setState(() => this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero));
        })
        .whenComplete(() => setState(() => loading = false));
  }

  @override
  void initState() {
    super.initState();
    ds.postframe(_refresh);
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return ds.Table(
      loading: loading,
      cause: cause,
      children: _attached,
      overlay: _overlay,
      empty: ds.Container(
        padding: defaults.padding,
        decoration: BoxDecoration(color: Colors.transparent, border: defaults.border),
        Center(
          child: Text('No publishers attached to this community'),
        ),
      ),
      leading: PublisherDropdown(
        current: _dropdown,
        readonly: true,
        help: const ds.Hint(Text("search the plugins this community does not publish through yet")),
        margin: EdgeInsets.only(bottom: defaults.margin.bottom),
        excluded: () => _attached.map((cp) => cp.publisherId),
        onSelected: _attach,
      ),
      ds.Table.expanded<api.CommunityPublisher>((v) {
        return SocialsPublisherRow(
          v,
          key: ValueKey(v.id),
          onDetach: (detached) {
            setState(() {
              _attached.removeWhere((cp) => cp.id == detached.id);
            });
          },
        );
      }),
    );
  }
}
