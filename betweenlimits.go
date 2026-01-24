package main

import "fmt"

func BetweenLimits(from, to rune) string {
         
          if from > to {
               from, to = to, from
}
         var STR string = " "
              for i := from +1; i < to; i++ {



                             STR += string(i)

}
return STR

     }







