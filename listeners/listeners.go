package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(NotifyOnCall),
	laravel.Listen(StartEscalation),
}
