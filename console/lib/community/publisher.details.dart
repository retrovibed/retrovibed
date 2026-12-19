import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/design.kit/inputs.dart' as inputs;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'api.dart' as api;
import 'api.scope.dart';

/// What an installed publisher actually is: the identity the catalog and every
/// community selection hang off, the module it resolves to on disk, and the
/// fields an operator owns.
///
/// The id leads because it is the only thing about a publisher that is stable -
/// a clone arrives unnamed and shows its id until someone names it here.
/// actions are plain widgets so the card does not care that they happen to be
/// clone and delete.
class PublisherDetails extends StatefulWidget {
  final api.PluginPublisher current;
  final List<Widget> actions;
  final void Function(api.PluginPublisher updated) onChange;

  const PublisherDetails(
    this.current, {
    super.key,
    this.actions = const [],
    this.onChange = ds.fnNoop,
  });

  @override
  State<PublisherDetails> createState() => _PublisherDetails();
}

class _PublisherDetails extends State<PublisherDetails> with ds.Stateful, ds.LoadingState {
  api.PluginPublisher _pending = api.PluginPublisher();

  Future<void> save() {
    if (uuidx.md5x(_pending.writeToJson()) == uuidx.md5x(widget.current.writeToJson())) {
      return Future.value();
    }

    setState(() => loading = true);
    return context.apicommunity.publishers
        .update(_pending, options: [context.authz.meta.request])
        .then((v) {
          setState(() {
            _pending = v.publisher.deepCopy();
            cause = ds.Cause.zero;
          });
          widget.onChange(v.publisher);
        })
        .catchError((cause) {
          setState(() => this.cause = ds.errors.cause.unauthorized(cause, onTap: () => this.cause = ds.Cause.zero));
        }, test: httpx.ErrorsTest.unauthorized)
        .catchError((cause) {
          setState(() => this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero));
        })
        .whenComplete(() => setState(() => loading = false));
  }

  @override
  void initState() {
    super.initState();
    loading = false;
    _pending = widget.current.deepCopy();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);

    return ds.Container(
      padding: defaults.padding,
      decoration: BoxDecoration(
        border: defaults.border,
        borderRadius: defaults.borderRadius,
      ),
      ds.loading.Guard(
        loading: loading,
        cause: cause,
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          spacing: defaults.spacing,
          children: [
            Row(
              mainAxisSize: MainAxisSize.max,
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Flexible(
                  child: SelectableText(
                    widget.current.id,
                    style: theme.textTheme.titleMedium,
                    maxLines: 1,
                  ),
                ),
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: widget.actions,
                ),
              ],
            ),
            forms.Field(
              label: Text('Name'),
              input: TextFormField(
                initialValue: _pending.description,
                onChanged: (v) => _pending.description = v.trim(),
                onFieldSubmitted: (_) => save(),
                onTapOutside: (_) => save(),
                decoration: InputDecoration(
                  // an unnamed publisher displays as its id, which is what a
                  // clone looks like until it is named.
                  hintText: widget.current.id,
                  border: OutlineInputBorder(),
                ),
              ),
            ),
            forms.Field(
              label: Text('Mimetype'),
              input: inputs.Mimetype(
                value: _pending.mimetype,
                presets: [(label: Text('publish plugin') as Widget, value: mimex.publish)],
                onChanged: (v) {
                  _pending.mimetype = v;
                  save();
                },
              ),
              help: Text('Mimetype records what the plugin publishes; it is what a community matches against.'),
            ),
            forms.Field(
              label: Text('Path'),
              input: SelectableText(
                widget.current.path,
                style: theme.textTheme.bodySmall,
                maxLines: 1,
              ),
            ),
            ds.Timestamp.iso8601(
              widget.current.createdAt,
              leading: Text('Installed: ', style: theme.textTheme.bodySmall),
            ),
          ],
        ),
      ),
    );
  }
}
