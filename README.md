# Just a quick learning project for Go. 


## My understanding at the start of this: 
All programming languages are just different levels of abstraction. 
In theory, you could just write out the 1s and 0s, but that gets annoying. 

So it makes sense to abstract out and that is where assembly comes in.
But assembly can get annoying as well so it makes sense to abstract up to C++. 
It makes it easier to manage memory but still gives you a lot of control. 

But not everyone needs that level of control. And there is no garbage collection and all.
So languages like Java exist. In my head, this is the point of abstraction where Go exists.
Roughly near Java but still lower-level because it doesn't need a runtime. 
It is compiled and not interpretted.

I'd guess that a level above is Python, which is a lot more beginner friendly. 
However, it makes a lot of assumptions and is slow. Which makes sense, cuz a lot people use libraries written in C (with some parts written in Python and C++)

In my head, I put tools like Claude Code a level higher, where you can speak in english and that input is converted down to code. In a sense, it is kind of like an interpreter.




## Unlike Java ...
Go just abstracts out different things.

It is a balance between being simple and readable
AND 
being multi-threaded and compiling fast.




The goal with this is to build a simple change counter program. 
I've had teachers use this to teach me to 
- debug Code
- handle errors, handle edge cases, AND to prevent a program crashing
(Credits to Brian Sea here)

Since then, I've borrowed this for when I teach other people how to code. 
Usually, we do this in Python or NodeJS though.

Since I want to do this in Go, the goal is to serve this as a small web-api.



## After intial commit:
- The documentation sucks. (I kinda wish they just made a man page for it)
It took me a second to figure out how to build hello.go into hello.exe instead of just hello

- fmt means format. it is the library for IO stuff in GoLang

--> Command Line args: https://go.dev/play/p/44uyYt_TRl

--> Cool video to watch: https://www.youtube.com/watch?v=446E-r0rXHI

- The video taught me that Go does type inference. Really surprised me that a language this relatively low level does that. To be fair, I haven't seen much.


- Go has something called a slice. Instead of an array AND you dont need paranthesis for if statements

- useful resource for the HTTP server: https://gobyexample.com/http-servers
I asked Claude why w (the ResponseWriter object) was needed. ResponseWriter is just an interface so you can swap it out with ResponseRecorder as well when you run tests
It is kinda like Flask just returning something. The print statement is just writing the body text into the response

- nil is Go's version of null
