import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'api.dart' as api;
import 'api.scope.dart';
import 'publisher.typography.dart';

Iterable<String> _none() => const [];

class PublisherDropdown extends StatefulWidget {
  final ValueNotifier<api.PluginPublisher> current;
  final List<Widget> trailing;
  final List<Widget> leading;
  final EdgeInsets margin;
  final Widget help;
  final bool readonly;
  // publisher ids to leave out of the results, read on every search.
  final Iterable<String> Function() excluded;
  final void Function(api.PluginPublisher selected) onSelected;
  const PublisherDropdown({
    super.key,
    required this.current,
    this.trailing = const [],
    this.leading = const [],
    this.help = const ds.Hint(const Text("select from known social media platforms")),
    this.readonly = false,
    this.excluded = _none,
    this.onSelected = ds.fnNoop,
    this.margin = EdgeInsets.zero,
  });

  @override
  State<PublisherDropdown> createState() => _PublisherDropdownState();
}

class _PublisherDropdownState extends State<PublisherDropdown> with ds.Stateful, ds.LoadingState {
  final TextEditingController _search = TextEditingController();
  // canRequestFocus is false so this button never leaves the FocusScope with
  // a focused descendant.
  final FocusNode _addFocus = FocusNode(canRequestFocus: false, skipTraversal: true);
  final ValueNotifier<int> _discovered = ValueNotifier<int>(0);
  Widget? _optional;

  void _refresh() {
    _search.clear();
    _search.text = widget.current.value.description;
  }

  @override
  void initState() {
    super.initState();
    widget.current.addListener(_refresh);
  }

  @override
  void dispose() {
    _addFocus.dispose();
    _discovered.dispose();
    super.dispose();
    widget.current.removeListener(_refresh);
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);

    return Column(
      mainAxisSize: MainAxisSize.min,
      spacing: defaults.spacing / 2,
      children: [
        ds.SearchDropdown.text(
          PublisherTypography.description(widget.current.value),
          decoration: InputDecoration(
            labelText: "pick plugin to attach",
          ),
          padding: EdgeInsets.zero,
          key: ValueKey(widget.current.value.id),
          controller: _search,
          textAlign: TextAlign.center,
          margin: widget.margin,
          help: widget.help,
          refresh: _discovered,
          leading: widget.leading,
          trailing: widget.trailing,
          onSearch: (query, onClick) {
            final req = api.PluginPublisherSearchRequest()
              ..query = query
              ..excluded.addAll(widget.excluded());
            return context.apicommunity.publishers.search(req, options: [context.authz.meta.request]).then((response) {
              if (response.items.isEmpty) return ds.Empty;
              return ds.Container(
                constraints: BoxConstraints(maxHeight: 400),
                ListView.builder(
                  shrinkWrap: true,
                  itemCount: response.items.length,
                  itemBuilder: (context, index) {
                    final current = response.items[index];
                    if (current.id == widget.current.value.id) {
                      // dont display the current item in the list.
                      return ds.Empty;
                    }

                    // the label, not the settings row: this is a picker, and a
                    // publisher's configuration, clone and delete belong to the
                    // catalog screen.
                    return ds.TableRow.single(
                      padding: defaults.padding,
                      PublisherTypography(current),
                      onTap: () {
                        widget.onSelected(current);
                        onClick();
                      },
                    );
                  },
                ),
              );
            });
          },
        ),
        ?_optional,
      ],
    );
  }
}
