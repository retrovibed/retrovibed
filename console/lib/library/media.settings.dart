import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/httpx.dart' as httpx;
import 'media.download.accordian.dart';
import 'known.media.accordian.dart';
import 'metadata.edit.dart';
import 'api.dart' as api;
import 'api.scope.dart';

class MediaSettings extends StatefulWidget {
  final media.Media current;
  final void Function(Future<media.Media> pending, {bool forced, bool autoclose}) onChange;
  final api.FnKnownSearch knownSearch;
  final EdgeInsets? margin;

  const MediaSettings({
    super.key,
    required this.current,
    required this.onChange,
    this.margin,
    this.knownSearch = api.known.search,
  });

  @override
  State<MediaSettings> createState() => _MediaSettingsState(current);
}

class _MediaSettingsState extends State<MediaSettings> {
  bool _dirty = false;
  media.Media _modified;

  _MediaSettingsState(this._modified);

  @override
  void deactivate() {
    if (_dirty) {
      context.apimedia.media
          .update(_modified.id, _modified, options: [context.authz.meta.request])
          .then((v) => widget.onChange(Future.value(v.media)));
    }

    super.deactivate();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final defaults = ds.Defaults.of(context);
    // resolved here, modals below sit outside of any scope above context.
    final endpoints = context.apimedia;
    return SelectionArea(
      child: ds.Container(
        padding: defaults.padding,
        margin: widget.margin ?? defaults.margin,
        decoration: BoxDecoration(color: theme.colorScheme.surfaceContainerLow),
        Column(
          mainAxisAlignment: MainAxisAlignment.start,
          mainAxisSize: MainAxisSize.max,
          spacing: defaults.spacing,
          children: [
            MediaEdit(
              current: _modified,
              padding: defaults.padding,
              deletable: ds.LoadingIconButton(
                icon: Icon(Icons.delete_forever_rounded),
                onPressed: () => ds.modals.asyncfn(
                  context,
                  ds.Confirmation.dangerous(
                    content: Text(
                      "Are you sure you want to delete ${_modified.description}?",
                    ),
                    onConfirm: (ctx) => httpx
                        .withRetry(
                          () => endpoints.media.delete(
                            _modified.id,
                            options: [ctx.authz.meta.request],
                          ),
                        )
                        .then((_) {
                          widget.onChange(Future.value(_modified), forced: true, autoclose: true);
                        }),
                  ),
                ),
              ),
              closable: ds.LoadingIconButton.close(
                onPressed: () async => widget.onChange(Future.value(widget.current), autoclose: true),
              ),
              onChange: (Future<media.Media> p) {
                p.then((v) {
                  setState(() {
                    _dirty = true;
                    _modified = v;
                  });
                });
              },
            ),
            KnownMediaAccordian(
              api.known.autodetect(_modified, get: context.apilibrary.known.get, options: [context.authz.meta.request]),
            ),
            if (!uuidx.isMinMax(uuidx.fromString(_modified.torrentId)))
              MediaDownloadAccordian(
                torrentId: _modified.torrentId,
                description: _modified.description,
                onReset: () => widget.onChange(Future.value(_modified), forced: true),
              ),
          ],
        ),
      ),
    );
  }
}
