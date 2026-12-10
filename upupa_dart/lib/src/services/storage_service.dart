import 'dart:typed_data';
import 'package:http/http.dart' as http;
import 'base_service.dart';

class StorageService extends BaseService {
  StorageService(super.client);

  String buildFileUrl({
    required String filename,
    bool thumb = false,
    int? width,
    int? height,
  }) {
    final base = client.baseUrl.replaceAll(RegExp(r'/+$'), '');
    final query = <String, String>{};
    if (thumb) query['thumb'] = '1';
    if (width != null) query['w'] = width.toString();
    if (height != null) query['h'] = height.toString();

    final uri = Uri.parse(
      '$base/api/v1/files/$filename',
    ).replace(queryParameters: query.isEmpty ? null : query);

    return uri.toString();
  }

  Future<Map<String, dynamic>?> uploadFile({
    required Uint8List bytes,
    required String filename,
  }) async {
    final base = client.baseUrl.replaceAll(RegExp(r'/+$'), '');
    final uri = Uri.parse('$base/api/v1/files/upload');
    final request = http.MultipartRequest('POST', uri);

    final headers = client.buildHeaders();
    headers.remove('Content-Type');
    request.headers.addAll(headers);

    request.files.add(
      http.MultipartFile.fromBytes('file', bytes, filename: filename),
    );

    final streamed = await client.sendStreamed(request);
    final response = await http.Response.fromStream(streamed);
    final decoded = handleResponse(response);
    return decoded is Map<String, dynamic> ? decoded : null;
  }

  Future<void> deleteFile(String filename) async {
    final response = await client.sendDelete('/api/v1/files/$filename');
    handleResponse(response);
  }
}
