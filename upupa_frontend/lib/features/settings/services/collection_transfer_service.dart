// upupa_frontend/lib/features/settings/services/collection_transfer_service.dart
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

typedef JsonMap = Map<String, dynamic>;
typedef HeaderMap = Map<String, String>;

class CollectionTransferService {
  static const String _baseUrl = 'http://127.0.0.1:8090/api/v1';

  Future<HeaderMap> _authHeaders() async {
    final prefs = await SharedPreferences.getInstance();
    final token = prefs.getString('auth_token');
    final headers = <String, String>{'Content-Type': 'application/json'};
    if (token != null && token.isNotEmpty) {
      headers['Authorization'] = 'Bearer $token';
    }
    return headers;
  }

  Future<JsonMap> exportCollections({List<String>? names}) async {
    final headers = await _authHeaders();
    final uri = Uri.parse('$_baseUrl/collections/export');

    final body = <String, dynamic>{};
    if (names != null && names.isNotEmpty) {
      body['names'] = names;
    }

    final response = await http.post(
      uri,
      headers: headers,
      body: jsonEncode(body),
    );

    final JsonMap decoded = response.body.isNotEmpty
        ? (jsonDecode(response.body) as JsonMap)
        : <String, dynamic>{};

    if (response.statusCode >= 200 && response.statusCode < 300) {
      return decoded;
    }

    throw Exception(
      decoded['error'] ?? 'Export failed (${response.statusCode})',
    );
  }

  Future<JsonMap> importCollections({
    required List<dynamic> collections,
    bool dryRun = false,
    bool deleteMissing = false,
  }) async {
    final headers = await _authHeaders();
    final uri = Uri.parse('$_baseUrl/collections/import');

    final response = await http.post(
      uri,
      headers: headers,
      body: jsonEncode({
        'collections': collections,
        'dryRun': dryRun,
        'deleteMissing': deleteMissing,
      }),
    );

    final JsonMap decoded = response.body.isNotEmpty
        ? (jsonDecode(response.body) as JsonMap)
        : <String, dynamic>{};

    if (response.statusCode >= 200 && response.statusCode < 300) {
      return decoded;
    }

    throw Exception(
      decoded['error'] ?? 'Import failed (${response.statusCode})',
    );
  }
}
