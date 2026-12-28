import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/design.kit/forms.dart' as forms;
import 'package:retrovibed/design.kit/inputs.dart' as inputs;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/mimex.dart' as mimex;
import 'api.dart' as api;
import 'community.pb.dart';
import 'publish.mode.edit.dart';
import 'visibility.selector.dart';

class CommunityEdit extends StatelessWidget {
  final Community community;
  final void Function(Community) onChange;
  final bool autofocus;
  final bool readOnly;
  final List<Widget> actions;

  const CommunityEdit({
    super.key,
    required this.community,
    required this.onChange,
    this.autofocus = false,
    this.readOnly = false,
    this.actions = const [],
  });

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);

    return forms.Container(
      decoration: BoxDecoration(borderRadius: defaults.borderRadius),
      Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: defaults.spacing,
        children: [
          forms.Field(
            label: Text(
              "URL: ${api.communities.canonicaluri(community.url)}",
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(color: Colors.grey, fontSize: 10),
            ),
            input: TextFormField(
              readOnly: readOnly,
              autofocus: !readOnly && autofocus,
              initialValue: api.communities.domain(community.url),
              onChanged: (v) {
                onChange(community..url = api.communities.canonicaluri(v.trim()));
              },
              decoration: InputDecoration(
                hintText: "example",
                border: OutlineInputBorder(),
              ),
              validator: (v) {
                if (v == null || v.trim().isEmpty) {
                  return 'domain name is required';
                }

                final uri = Uri.tryParse(v.trim());
                if (uri == null || !uri.isAbsolute) {
                  return 'must be a valid url';
                }

                return null;
              },
            ),
            trailing: actions,
          ),
          forms.Field(
            label: Text('Description'),
            input: TextFormField(
              autofocus: readOnly && autofocus,
              initialValue: community.description,
              onChanged: (v) => onChange(community..description = v.trim()),
              decoration: InputDecoration(
                hintText: 'description',
                border: OutlineInputBorder(),
              ),
            ),
          ),
          forms.Field(
            label: Text('Mimetype'),
            input: inputs.Mimetype(
              value: community.mimetype,
              presets: [
                (label: Text('binary (default)') as Widget, value: mimex.binary),
                (label: Text('audio') as Widget, value: mimex.audio),
                (label: Text('search plugin') as Widget, value: mimex.search),
                (label: Text('publish plugin') as Widget, value: mimex.publish),
                (label: Text('community plugin') as Widget, value: mimex.community),
                if (context.developer.alpha) ...[
                  (label: Text('metadata archive') as Widget, value: mimex.mediaarchive),
                  (label: Text('neural') as Widget, value: mimex.neural),
                ],
              ],
              onChanged: (v) => onChange(community..mimetype = v),
            ),
            help: Text(
              'Mimetype is used to provide the default to content uploaded to this commmunity, generally speaking you should leave it defaulted',
            ),
          ),
          VisibilitySelector(
            hidden: community.hidden,
            onChanged: (v) => onChange(community..hidden = v),
          ),
          PublishModeEdit(
            publishMode: community.defaultPublishMode,
            onChanged: (v) => onChange(community..defaultPublishMode = v),
          ),
        ],
      ),
    );
  }
}
