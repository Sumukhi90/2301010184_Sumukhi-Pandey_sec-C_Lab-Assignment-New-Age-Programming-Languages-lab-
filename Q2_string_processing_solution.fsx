open System

let reverse (s: string) = String(Array.rev (s.ToCharArray()))
let isPalindrome (s: string) = s = reverse s

let transform (s: string) =
    match s with
    | _ when Seq.forall Char.IsLetter s -> s.ToUpper()
    | _ when Seq.forall Char.IsDigit s -> s + s
    | _ -> s

for s in ["level"; "hello"] do
    printfn "%s reversed: %s, palindrome: %b" s (reverse s) (isPalindrome s)

for s in ["abc"; "123"; "a1b"] do
    printfn "%s -> %s" s (transform s)
