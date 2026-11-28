# 2. Service repository — `brand-data-reader.prague`

A consuming service imports the shared schema and declares only what it reads.

```protop
revision 1;

namespace BrandReader.Services.Cache;

import "prague.prague";

view SlimShow of Show {
  event_id as id;

  genre_id;
  country_id;
  tour_id;
  headliner_id;

  venue;
  genre;
}

view SlimQuote of Quote {
  name;
  timestamp;
}

view SlimTicketType of TicketType {
  key as id;

  event_id;
  id as ticket_type_id;

  name;

  status;
  status_manual;
  status_watch_dog;

  limit_manual_single;
  timestamp;

  SlimQuote quotes;
}
```

A service may also declare tables of its own — for caches it produces and owns, which no other service reads:

```protop
table TicketTypeBrandSettings
  [cs: DataCache]
{
  key int64 ticket_type_id = 1;
  bool is_enabled = 2;
}
```

That is the pressure valve. The shared repo gates only what is actually shared.

A view's source may be qualified too, `view CurrencyInfo of Contracts.CurrencyInfo`, and a view may keep its source's name: in `view CurrencyInfo of CurrencyInfo` the source is the imported table the view's own name shadows, because a view is never its own source. Everywhere else in that file `CurrencyInfo` means the view, so another view of the table writes the qualified name.

A file sees its own declarations and those of the files it imports, not transitively. Each one is in scope by its name and by its namespace-qualified name: `Currency` and `Contracts.Currency` name the same enum once `contracts.prague` is imported. The qualified form never brings anything into scope that an import did not, and it emits as the declaration's own name, with the backend importing its namespace as it does for the short form.
